package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	civilizationFile        = "civilizations.json"
	civilizationMaxCount    = 31
	civilizationMaxDepth    = 4
	civilizationMaxChildren = 2
	civilizationLoopPeriod  = time.Minute
	civilizationMaxBytes    = 1 << 20
	ortekkVersion           = "ORTEKK/1"
)

type Civilization struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	ParentID   string            `json:"parent_id,omitempty"`
	Generation int               `json:"generation"`
	Language   string            `json:"language"`
	Lexicon    map[string]string `json:"lexicon"`
	State      string            `json:"state"`
	CreatedAt  time.Time         `json:"created_at"`
}

type civilizationRegistry struct {
	Civilizations []Civilization        `json:"civilizations"`
	Messages      []CivilizationMessage `json:"messages"`
}

type CivilizationMessage struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Language  string    `json:"language"`
	Token     string    `json:"token"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

type terminalRequest struct {
	Utterance string `json:"utterance"`
}

type terminalResponse struct {
	Message       string                `json:"message"`
	Civilizations []Civilization        `json:"civilizations"`
	Messages      []CivilizationMessage `json:"messages"`
}

type civilizationCommand struct {
	Action string
	Target string
	Name   string
}

var errCivilizationRegistryMissing = errors.New("civilization registry does not exist")

func civilizationPath(dataDir string) string {
	return filepath.Join(dataDir, civilizationFile)
}

func civilizationLexicon(id string) map[string]string {
	lexicon := make(map[string]string, 6)
	for _, action := range []string{"help", "list", "status", "pause", "resume", "branch", "hello", "ack", "flow"} {
		digest := sha256.Sum256([]byte(id + ":" + action))
		lexicon[action] = "c-" + hex.EncodeToString(digest[:4])
	}
	return lexicon
}

func newCivilization(id, name, parentID string, generation int) Civilization {
	return Civilization{
		ID:         id,
		Name:       name,
		ParentID:   parentID,
		Generation: generation,
		Language:   ortekkVersion + "/" + id,
		Lexicon:    civilizationLexicon(id),
		State:      "active",
		CreatedAt:  time.Now().UTC(),
	}
}

func (s *Server) loadCivilizationsLocked() (civilizationRegistry, error) {
	path := civilizationPath(s.config.DataDir)
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return civilizationRegistry{}, errCivilizationRegistryMissing
	}
	if err != nil {
		return civilizationRegistry{}, fmt.Errorf("open civilization registry: %w", err)
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, civilizationMaxBytes+1))
	if err != nil {
		return civilizationRegistry{}, fmt.Errorf("read civilization registry: %w", err)
	}
	if len(raw) > civilizationMaxBytes {
		return civilizationRegistry{}, fmt.Errorf("civilization registry exceeds size limit")
	}
	var registry civilizationRegistry
	if err := json.Unmarshal(raw, &registry); err != nil {
		return civilizationRegistry{}, fmt.Errorf("decode civilization registry: %w", err)
	}
	if err := validateCivilizationRegistry(registry); err != nil {
		return civilizationRegistry{}, err
	}
	return registry, nil
}

func validateCivilizationRegistry(registry civilizationRegistry) error {
	if len(registry.Civilizations) == 0 || len(registry.Civilizations) > civilizationMaxCount {
		return fmt.Errorf("civilization registry has invalid count")
	}
	byID := make(map[string]Civilization, len(registry.Civilizations))
	roots := 0
	for _, civ := range registry.Civilizations {
		if !validNodeID(civ.ID) || !validNodeID(civ.Name) ||
			civ.Generation < 0 || civ.Generation > civilizationMaxDepth ||
			(civ.State != "active" && civ.State != "paused") ||
			civ.Language != ortekkVersion+"/"+civ.ID ||
			!sameLexicon(civ.Lexicon, civilizationLexicon(civ.ID)) {
			return fmt.Errorf("civilization registry contains invalid entry %q", civ.ID)
		}
		if _, exists := byID[civ.ID]; exists {
			return fmt.Errorf("civilization registry contains duplicate ID %q", civ.ID)
		}
		byID[civ.ID] = civ
		if civ.ParentID == "" {
			roots++
			if civ.Generation != 0 {
				return fmt.Errorf("root civilization %q has invalid generation", civ.ID)
			}
		}
	}
	if roots != 1 {
		return fmt.Errorf("civilization tree must contain exactly one root")
	}
	children := make(map[string]int, len(byID))
	for _, civ := range registry.Civilizations {
		if civ.ParentID == "" {
			continue
		}
		parent, exists := byID[civ.ParentID]
		if !exists || parent.Generation+1 != civ.Generation {
			return fmt.Errorf("civilization %q has invalid parent", civ.ID)
		}
		children[civ.ParentID]++
		if children[civ.ParentID] > civilizationMaxChildren {
			return fmt.Errorf("civilization %q exceeds child limit", civ.ParentID)
		}
	}
	if len(registry.Messages) > civilizationMaxCount*2 {
		return fmt.Errorf("civilization message history exceeds limit")
	}
	for _, message := range registry.Messages {
		from, fromExists := byID[message.From]
		_, toExists := byID[message.To]
		if !fromExists || !toExists || message.From == message.To ||
			message.Language != from.Language || from.Lexicon[message.Action] != message.Token ||
			(message.Action != "hello" && message.Action != "ack") {
			return fmt.Errorf("civilization registry contains invalid message")
		}
	}
	return nil
}

func sameLexicon(actual, expected map[string]string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for action, token := range expected {
		if actual[action] != token {
			return false
		}
	}
	return true
}

func persistCivilizations(dataDir string, registry civilizationRegistry) error {
	if err := validateCivilizationRegistry(registry); err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return fmt.Errorf("create civilization data directory: %w", err)
	}
	raw, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return fmt.Errorf("encode civilization registry: %w", err)
	}
	temporary, err := os.CreateTemp(dataDir, ".civilizations-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary civilization registry: %w", err)
	}
	tempPath := temporary.Name()
	defer os.Remove(tempPath)
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("secure temporary civilization registry: %w", err)
	}
	if _, err := temporary.Write(raw); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write civilization registry: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync civilization registry: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close civilization registry: %w", err)
	}
	if err := os.Rename(tempPath, civilizationPath(dataDir)); err != nil {
		return fmt.Errorf("replace civilization registry: %w", err)
	}
	return nil
}

func (s *Server) initializeCivilizations() error {
	s.civilizationMu.Lock()
	defer s.civilizationMu.Unlock()
	registry, err := s.loadCivilizationsLocked()
	if err == nil {
		return nil
	}
	if !errors.Is(err, errCivilizationRegistryMissing) {
		return err
	}
	registry = civilizationRegistry{Civilizations: []Civilization{
		newCivilization("civ-root", "root", "", 0),
	}}
	if err := persistCivilizations(s.config.DataDir, registry); err != nil {
		return err
	}
	if err := appendAudit(s.config.DataDir, AuditEvent{Action: "civilization.seeded", Target: "civ-root", Result: "created"}); err != nil {
		return fmt.Errorf("audit civilization seed: %w", err)
	}
	return nil
}

func (s *Server) startCivilizationLoop(ctx context.Context) {
	ticker := time.NewTicker(civilizationLoopPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.growCivilizationTree(); err != nil {
				log.Printf("civilization growth cycle failed: %v", err)
			}
		}
	}
}

func (s *Server) growCivilizationTree() (Civilization, error) {
	s.civilizationMu.Lock()
	defer s.civilizationMu.Unlock()
	registry, err := s.loadCivilizationsLocked()
	if err != nil {
		return Civilization{}, err
	}
	if len(registry.Civilizations) >= civilizationMaxCount {
		return Civilization{}, nil
	}

	children := make(map[string]int, len(registry.Civilizations))
	for _, civ := range registry.Civilizations {
		if civ.ParentID != "" {
			children[civ.ParentID]++
		}
	}
	parents := append([]Civilization(nil), registry.Civilizations...)
	sort.Slice(parents, func(i, j int) bool {
		if parents[i].Generation != parents[j].Generation {
			return parents[i].Generation < parents[j].Generation
		}
		return parents[i].ID < parents[j].ID
	})
	for _, parent := range parents {
		if parent.State != "active" || parent.Generation >= civilizationMaxDepth ||
			children[parent.ID] >= civilizationMaxChildren {
			continue
		}
		id := fmt.Sprintf("civ-%03d", len(registry.Civilizations))
		child := newCivilization(id, "branch-"+id, parent.ID, parent.Generation+1)
		registry.Civilizations = append(registry.Civilizations, child)
		appendORTEKKHandshake(&registry, parent, child)
		if err := appendAudit(s.config.DataDir, AuditEvent{
			Action: "civilization.grown", Target: child.ID, Result: "created",
			Details: map[string]any{"parent_id": parent.ID, "generation": child.Generation},
		}); err != nil {
			return Civilization{}, fmt.Errorf("audit autonomous branch: %w", err)
		}
		if err := persistCivilizations(s.config.DataDir, registry); err != nil {
			return Civilization{}, err
		}
		return child, nil
	}
	return Civilization{}, nil
}

func (s *Server) civilizationTerminal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request terminalRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid terminal request"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "request must contain one JSON object"})
		return
	}
	utterance := strings.TrimSpace(request.Utterance)
	if len(utterance) == 0 || len(utterance) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "utterance must be 1-256 characters"})
		return
	}

	s.civilizationMu.Lock()
	defer s.civilizationMu.Unlock()
	registry, err := s.loadCivilizationsLocked()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "civilization tree is unavailable"})
		return
	}
	command, err := interpretCivilizationCommand(utterance, registry.Civilizations)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	message, changedID, err := applyCivilizationCommand(command, &registry)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if changedID != "" {
		if err := appendAudit(s.config.DataDir, AuditEvent{
			Action: "civilization." + command.Action, Target: changedID, Result: "accepted",
		}); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not record terminal action"})
			return
		}
		if err := persistCivilizations(s.config.DataDir, registry); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not persist civilization tree"})
			return
		}
	}
	writeJSON(w, http.StatusOK, terminalResponse{
		Message: message, Civilizations: registry.Civilizations, Messages: registry.Messages,
	})
}

func interpretCivilizationCommand(utterance string, civilizations []Civilization) (civilizationCommand, error) {
	text := strings.ToLower(strings.TrimSpace(utterance))
	for _, civ := range civilizations {
		words := strings.Fields(text)
		if len(words) == 0 {
			break
		}
		for action, token := range civ.Lexicon {
			if words[0] != token {
				continue
			}
			target := civ.ID
			if action == "list" || action == "help" {
				return civilizationCommand{Action: action, Target: target}, nil
			}
			if action == "hello" || action == "ack" {
				continue
			}
			if action == "flow" {
				if len(words) != 1 {
					return civilizationCommand{}, fmt.Errorf("język %s: token steruje tylko własnym przepływem", civ.Language)
				}
				return civilizationCommand{Action: action, Target: target}, nil
			}
			if action == "branch" {
				if len(words) != 2 {
					return civilizationCommand{}, fmt.Errorf("język %s: podaj nazwę nowej gałęzi po tokenie", civ.Language)
				}
				return civilizationCommand{Action: action, Target: target, Name: words[1]}, nil
			}
			if len(words) != 1 {
				return civilizationCommand{}, fmt.Errorf("język %s: token steruje tylko własną gałęzią", civ.Language)
			}
			return civilizationCommand{Action: action, Target: target}, nil
		}
	}

	switch {
	case text == "pomoc" || text == "help":
		return civilizationCommand{Action: "help"}, nil
	case text == "ortekk" || text == "ortekk os si":
		return civilizationCommand{Action: "start"}, nil
	case text == "pokaż drzewo" || text == "pokaż gałęzie" || text == "lista gałęzi" ||
		text == "list branches" || text == "show tree":
		return civilizationCommand{Action: "list"}, nil
	case text == "pokaż przepływ" || text == "show flow":
		return civilizationCommand{Action: "flow"}, nil
	case text == "stan" || text == "status":
		return civilizationCommand{Action: "status"}, nil
	case strings.HasPrefix(text, "stan ") || strings.HasPrefix(text, "status ") ||
		strings.HasPrefix(text, "opisz "):
		return civilizationCommand{Action: "status", Target: lastField(text)}, nil
	case strings.HasPrefix(text, "wstrzymaj ") || strings.HasPrefix(text, "pause "):
		return civilizationCommand{Action: "pause", Target: lastField(text)}, nil
	case strings.HasPrefix(text, "wznów ") || strings.HasPrefix(text, "resume "):
		return civilizationCommand{Action: "resume", Target: lastField(text)}, nil
	case strings.HasPrefix(text, "utwórz gałąź ") || strings.HasPrefix(text, "utworz galaz ") ||
		strings.HasPrefix(text, "create branch "):
		return civilizationCommand{Action: "branch", Target: "civ-root", Name: lastField(text)}, nil
	default:
		return civilizationCommand{}, fmt.Errorf("nieznane polecenie; użyj „pomoc” albo tokenu z własnego języka cywilizacji")
	}
}

func lastField(value string) string {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}
	return fields[len(fields)-1]
}

func applyCivilizationCommand(command civilizationCommand, registry *civilizationRegistry) (string, string, error) {
	switch command.Action {
	case "help":
		return "Polecenia lokalne: pokaż drzewo, pokaż przepływ, stan <id>, wstrzymaj <id>, wznów <id>, utwórz gałąź <nazwa>. Każda gałąź ma własny słownik; komendy nie uruchamiają shell ani działań na hostach.", "", nil
	case "start":
		return fmt.Sprintf("ORTEKK OS SI aktywne. Terminal gotowy; drzewo zawiera %d cywilizacji. Wpisz „pomoc”, aby zobaczyć polecenia.", len(registry.Civilizations)), "", nil
	case "list":
		return fmt.Sprintf("Drzewo: %d/%d cywilizacji; %d wiadomości ORTEKK; autonomiczny wzrost ograniczony do głębokości %d.", len(registry.Civilizations), civilizationMaxCount, len(registry.Messages), civilizationMaxDepth), "", nil
	case "flow":
		ortekkBytes, jsonBytes := measureCivilizationMessages(registry.Messages)
		difference := 0.0
		if jsonBytes > 0 {
			difference = 100 * float64(jsonBytes-ortekkBytes) / float64(jsonBytes)
		}
		return fmt.Sprintf("Payload lokalnych komunikatów: ORTEKK %d B, JSON %d B, różnica %.1f%%. To porównanie rozmiaru syntetycznego payloadu, nie przepustowość sieci.", ortekkBytes, jsonBytes, difference), "", nil
	case "status":
		if command.Target == "" {
			return fmt.Sprintf("Aktywne: %d · wstrzymane: %d · łącznie: %d.", countCivilizations(registry.Civilizations, "active"), countCivilizations(registry.Civilizations, "paused"), len(registry.Civilizations)), "", nil
		}
		civ, index := findCivilization(registry.Civilizations, command.Target)
		if index < 0 {
			return "", "", fmt.Errorf("nie znaleziono gałęzi %q", command.Target)
		}
		return fmt.Sprintf("%s · %s · gen %d · %s · język %s · model własnego stanu jest symulowany, bez deklaracji świadomości", civ.ID, civ.State, civ.Generation, civ.Name, civ.Language), "", nil
	case "pause", "resume":
		civ, index := findCivilization(registry.Civilizations, command.Target)
		if index < 0 {
			return "", "", fmt.Errorf("nie znaleziono gałęzi %q", command.Target)
		}
		state := "paused"
		if command.Action == "resume" {
			state = "active"
		}
		if registry.Civilizations[index].State == state {
			return fmt.Sprintf("%s już ma stan %s.", civ.ID, state), "", nil
		}
		registry.Civilizations[index].State = state
		return fmt.Sprintf("%s: stan %s.", civ.ID, state), civ.ID, nil
	case "branch":
		parent, index := findCivilization(registry.Civilizations, command.Target)
		if index < 0 {
			return "", "", fmt.Errorf("nie znaleziono rodzica %q", command.Target)
		}
		if parent.State != "active" {
			return "", "", fmt.Errorf("wstrzymana gałąź nie może utworzyć potomka")
		}
		name := normalizeCivilizationName(command.Name)
		if !validNodeID(name) {
			return "", "", fmt.Errorf("nazwa może zawierać tylko litery ASCII, cyfry, kropki, myślniki i podkreślenia")
		}
		if len(registry.Civilizations) >= civilizationMaxCount ||
			parent.Generation >= civilizationMaxDepth ||
			countChildren(registry.Civilizations, parent.ID) >= civilizationMaxChildren {
			return "", "", fmt.Errorf("osiągnięto limit drzewa lub potomków")
		}
		for _, existing := range registry.Civilizations {
			if existing.Name == name {
				return "", "", fmt.Errorf("nazwa gałęzi %q jest już zajęta", name)
			}
		}
		id := fmt.Sprintf("civ-%03d", len(registry.Civilizations))
		child := newCivilization(id, name, parent.ID, parent.Generation+1)
		registry.Civilizations = append(registry.Civilizations, child)
		appendORTEKKHandshake(registry, parent, child)
		return fmt.Sprintf("Utworzono %s · rodzic %s · język %s.", child.ID, parent.ID, child.Language), child.ID, nil
	default:
		return "", "", fmt.Errorf("nieobsługiwana operacja terminala")
	}
}

func normalizeCivilizationName(name string) string {
	return strings.ReplaceAll(strings.TrimSpace(strings.ToLower(name)), " ", "-")
}

func findCivilization(civilizations []Civilization, target string) (Civilization, int) {
	target = strings.TrimSpace(strings.ToLower(target))
	for i, civ := range civilizations {
		if strings.ToLower(civ.ID) == target || strings.ToLower(civ.Name) == target {
			return civ, i
		}
	}
	return Civilization{}, -1
}

func countChildren(civilizations []Civilization, parentID string) int {
	count := 0
	for _, civ := range civilizations {
		if civ.ParentID == parentID {
			count++
		}
	}
	return count
}

func countCivilizations(civilizations []Civilization, state string) int {
	count := 0
	for _, civ := range civilizations {
		if civ.State == state {
			count++
		}
	}
	return count
}

func appendORTEKKHandshake(registry *civilizationRegistry, parent, child Civilization) {
	now := time.Now().UTC()
	registry.Messages = append(registry.Messages,
		CivilizationMessage{
			From: parent.ID, To: child.ID, Language: parent.Language,
			Token: parent.Lexicon["hello"], Action: "hello", CreatedAt: now,
		},
		CivilizationMessage{
			From: child.ID, To: parent.ID, Language: child.Language,
			Token: child.Lexicon["ack"], Action: "ack", CreatedAt: now,
		},
	)
}

func measureCivilizationMessages(messages []CivilizationMessage) (ortekkBytes, jsonBytes int) {
	for _, message := range messages {
		ortekkBytes += len(ortekkVersion + "|" + message.From + "|" + message.To + "|" + message.Token)
		encoded, err := json.Marshal(struct {
			From     string `json:"from"`
			To       string `json:"to"`
			Language string `json:"language"`
			Action   string `json:"action"`
		}{
			From: message.From, To: message.To, Language: message.Language, Action: message.Action,
		})
		if err == nil {
			jsonBytes += len(encoded)
		}
	}
	return ortekkBytes, jsonBytes
}
