package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/vault"
	"github.com/google/uuid"
)

const (
	currentSchemaVersion = 1
	maxActivities        = 200
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("record not found")

// Store manages durable, encrypted JSON persistence with atomic writes.
type Store struct {
	mu      sync.RWMutex
	dataDir string
	dbPath  string
	vault   *vault.Vault
	db      Database
}

// DefaultExitPolicy returns safe Fail-Closed defaults aligned with Claude availability.
func DefaultExitPolicy() ExitPolicyConfig {
	return ExitPolicyConfig{
		FailClosed:         true,
		BlockedCountries:   []string{"CN", "HK", "MO", "RU", "BY", "KP", "IR", "SY", "CU", "AF"},
		AllowedCountries:   nil,
		DenyDatacenterWarn: true,
		BlockIPv6:          true,
		BlockQUIC:          true,
		BlockLAN:           true,
		EnforceRemoteDNS:   true,
		ProtectSSHPort:     true,
		MaxClockDriftSec:   5,
	}
}

// DefaultSettings returns initial user settings.
func DefaultSettings() AppSettings {
	return AppSettings{
		Language:        "zh-CN",
		Theme:           "dark",
		DefaultDriver:   "auto",
		DefaultCore:     "mihomo",
		DefaultRegion:   "US-CA",
		BaseProxyPort:   17890,
		GeoIPTimeoutSec: 12,
	}
}

// Open initializes the store in dataDir, creating files if needed.
func Open(dataDir string) (*Store, error) {
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			dataDir = ".haizhu-data"
		} else {
			dataDir = filepath.Join(home, ".haizhu-claude-vm")
		}
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("mkdir data dir: %w", err)
	}
	v, err := vault.Open(dataDir)
	if err != nil {
		return nil, fmt.Errorf("open vault: %w", err)
	}
	s := &Store{
		dataDir: dataDir,
		dbPath:  filepath.Join(dataDir, "state.json"),
		vault:   v,
		db: Database{
			SchemaVersion: currentSchemaVersion,
			Nodes:         []ProxyNode{},
			Subscriptions: []Subscription{},
			Boxes:         []Box{},
			SSHHosts:      []SSHHost{},
			ExitPolicy:    DefaultExitPolicy(),
			Settings:      DefaultSettings(),
			Activities:    []ActivityEvent{},
		},
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// DataDir returns the absolute data directory path.
func (s *Store) DataDir() string {
	return s.dataDir
}

// BundlesDir returns the directory where VM bundles are written.
func (s *Store) BundlesDir() string {
	return filepath.Join(s.dataDir, "bundles")
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return s.saveLocked()
		}
		return fmt.Errorf("read state.json: %w", err)
	}
	var db Database
	if err := json.Unmarshal(raw, &db); err != nil {
		return fmt.Errorf("parse state.json: %w", err)
	}
	if db.SchemaVersion == 0 {
		db.SchemaVersion = currentSchemaVersion
	}
	if db.Nodes == nil {
		db.Nodes = []ProxyNode{}
	}
	if db.Subscriptions == nil {
		db.Subscriptions = []Subscription{}
	}
	if db.Boxes == nil {
		db.Boxes = []Box{}
	}
	if db.SSHHosts == nil {
		db.SSHHosts = []SSHHost{}
	}
	if db.Activities == nil {
		db.Activities = []ActivityEvent{}
	}
	if len(db.ExitPolicy.BlockedCountries) == 0 && !db.ExitPolicy.FailClosed {
		db.ExitPolicy = DefaultExitPolicy()
	}
	if db.Settings.BaseProxyPort == 0 {
		db.Settings.BaseProxyPort = 17890
	}
	if db.Settings.Language == "" {
		db.Settings.Language = "zh-CN"
	}
	if db.Settings.Theme == "" {
		db.Settings.Theme = "dark"
	}
	if db.Settings.DefaultDriver == "" {
		db.Settings.DefaultDriver = "auto"
	}
	if db.Settings.DefaultCore == "" {
		db.Settings.DefaultCore = "mihomo"
	}
	if db.Settings.DefaultRegion == "" {
		db.Settings.DefaultRegion = "US-CA"
	}
	if db.Settings.GeoIPTimeoutSec == 0 {
		db.Settings.GeoIPTimeoutSec = 12
	}
	s.db = db
	return nil
}

func (s *Store) saveLocked() error {
	encoded, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	tmp := s.dbPath + ".tmp"
	if err := os.WriteFile(tmp, encoded, 0o600); err != nil {
		return fmt.Errorf("write tmp state: %w", err)
	}
	if err := os.Rename(tmp, s.dbPath); err != nil {
		// Windows fallback if destination replace fails intermittently.
		_ = os.Remove(s.dbPath)
		if err2 := os.Rename(tmp, s.dbPath); err2 != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("rename state: %w", err2)
		}
	}
	return nil
}

// AddActivity appends an activity timeline entry (newest first).
func (s *Store) AddActivity(level, category, title, detail, targetID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ev := ActivityEvent{
		ID:        uuid.NewString()[:8],
		Level:     level,
		Category:  category,
		Title:     title,
		Detail:    vault.Redact(detail),
		TargetID:  targetID,
		CreatedAt: time.Now().UTC(),
	}
	s.db.Activities = append([]ActivityEvent{ev}, s.db.Activities...)
	if len(s.db.Activities) > maxActivities {
		s.db.Activities = s.db.Activities[:maxActivities]
	}
	_ = s.saveLocked()
}

// ListActivities returns recent activity events.
func (s *Store) ListActivities(limit int) []ActivityEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.db.Activities) {
		limit = len(s.db.Activities)
	}
	out := make([]ActivityEvent, limit)
	copy(out, s.db.Activities[:limit])
	return out
}

// ---------- Proxy Nodes ----------

func (s *Store) encryptNode(n ProxyNode) (ProxyNode, error) {
	var err error
	if n.Password != "" {
		if n.Password, err = s.vault.Encrypt(n.Password); err != nil {
			return n, err
		}
	}
	if n.UUID != "" {
		if n.UUID, err = s.vault.Encrypt(n.UUID); err != nil {
			return n, err
		}
	}
	if n.ObfsPassword != "" {
		if n.ObfsPassword, err = s.vault.Encrypt(n.ObfsPassword); err != nil {
			return n, err
		}
	}
	if n.RawURI != "" {
		if n.RawURI, err = s.vault.Encrypt(n.RawURI); err != nil {
			return n, err
		}
	}
	return n, nil
}

func (s *Store) decryptNode(n ProxyNode) ProxyNode {
	if v, err := s.vault.Decrypt(n.Password); err == nil {
		n.Password = v
	}
	if v, err := s.vault.Decrypt(n.UUID); err == nil {
		n.UUID = v
	}
	if v, err := s.vault.Decrypt(n.ObfsPassword); err == nil {
		n.ObfsPassword = v
	}
	if v, err := s.vault.Decrypt(n.RawURI); err == nil {
		n.RawURI = v
	}
	n.HasSecret = n.Password != "" || n.UUID != "" || n.ObfsPassword != ""
	return n
}

// SanitizeNode returns a safe copy suitable for public API JSON responses.
func SanitizeNode(n ProxyNode) ProxyNode {
	n.HasSecret = n.Password != "" || n.UUID != "" || n.ObfsPassword != ""
	if n.Password != "" {
		n.Password = ""
	}
	if n.UUID != "" {
		n.UUID = vault.Mask(n.UUID)
	}
	if n.ObfsPassword != "" {
		n.ObfsPassword = ""
	}
	n.RawURI = ""
	return n
}

func (s *Store) ListNodes(sanitize bool) []ProxyNode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ProxyNode, len(s.db.Nodes))
	for i, n := range s.db.Nodes {
		dec := s.decryptNode(n)
		if sanitize {
			out[i] = SanitizeNode(dec)
		} else {
			out[i] = dec
		}
	}
	return out
}

func (s *Store) GetNode(id string, sanitize bool) (ProxyNode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, n := range s.db.Nodes {
		if n.ID == id {
			dec := s.decryptNode(n)
			if sanitize {
				return SanitizeNode(dec), nil
			}
			return dec, nil
		}
	}
	return ProxyNode{}, ErrNotFound
}

func (s *Store) UpsertNode(n ProxyNode) (ProxyNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if n.ID == "" {
		n.ID = "node-" + uuid.NewString()[:8]
	}
	if n.Status == "" {
		n.Status = "untested"
	}
	idx := -1
	for i, cur := range s.db.Nodes {
		if cur.ID == n.ID {
			idx = i
			break
		}
	}
	if idx >= 0 {
		prev := s.decryptNode(s.db.Nodes[idx])
		if n.Password == "" {
			n.Password = prev.Password
		}
		if n.UUID == "" || n.UUID == vault.Mask(prev.UUID) {
			n.UUID = prev.UUID
		}
		if n.ObfsPassword == "" {
			n.ObfsPassword = prev.ObfsPassword
		}
		if n.RawURI == "" {
			n.RawURI = prev.RawURI
		}
		n.CreatedAt = prev.CreatedAt
		n.UpdatedAt = now
	} else {
		n.CreatedAt = now
		n.UpdatedAt = now
	}
	enc, err := s.encryptNode(n)
	if err != nil {
		return ProxyNode{}, err
	}
	if idx >= 0 {
		s.db.Nodes[idx] = enc
	} else {
		s.db.Nodes = append(s.db.Nodes, enc)
	}
	if err := s.saveLocked(); err != nil {
		return ProxyNode{}, err
	}
	return s.decryptNode(enc), nil
}

func (s *Store) UpdateNodeProbe(id string, latencyMs int, status string, geo *GeoInfo, lastErr string) (ProxyNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for i, n := range s.db.Nodes {
		if n.ID == id {
			s.db.Nodes[i].LatencyMs = latencyMs
			s.db.Nodes[i].Status = status
			if geo != nil {
				s.db.Nodes[i].Geo = geo
			}
			s.db.Nodes[i].LastError = vault.Redact(lastErr)
			s.db.Nodes[i].LastCheckedAt = &now
			s.db.Nodes[i].UpdatedAt = now
			if err := s.saveLocked(); err != nil {
				return ProxyNode{}, err
			}
			return s.decryptNode(s.db.Nodes[i]), nil
		}
	}
	return ProxyNode{}, ErrNotFound
}

func (s *Store) DeleteNode(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, n := range s.db.Nodes {
		if n.ID == id {
			s.db.Nodes = append(s.db.Nodes[:i], s.db.Nodes[i+1:]...)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

// ---------- Subscriptions ----------

func (s *Store) ListSubscriptions() []Subscription {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Subscription, len(s.db.Subscriptions))
	copy(out, s.db.Subscriptions)
	return out
}

func (s *Store) UpsertSubscription(sub Subscription) (Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if sub.ID == "" {
		sub.ID = "sub-" + uuid.NewString()[:8]
		sub.CreatedAt = now
	}
	for i, cur := range s.db.Subscriptions {
		if cur.ID == sub.ID || (sub.URL != "" && cur.URL == sub.URL) {
			sub.ID = cur.ID
			sub.CreatedAt = cur.CreatedAt
			s.db.Subscriptions[i] = sub
			return sub, s.saveLocked()
		}
	}
	s.db.Subscriptions = append(s.db.Subscriptions, sub)
	return sub, s.saveLocked()
}

func (s *Store) DeleteSubscription(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, cur := range s.db.Subscriptions {
		if cur.ID == id {
			s.db.Subscriptions = append(s.db.Subscriptions[:i], s.db.Subscriptions[i+1:]...)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

// ---------- Boxes ----------

func (s *Store) encryptBox(b Box) (Box, error) {
	if b.Account.APIKey != "" {
		enc, err := s.vault.Encrypt(b.Account.APIKey)
		if err != nil {
			return b, err
		}
		b.Account.APIKey = enc
	}
	return b, nil
}

func (s *Store) decryptBox(b Box) Box {
	if b.Account.APIKey != "" {
		if v, err := s.vault.Decrypt(b.Account.APIKey); err == nil {
			b.Account.APIKey = v
		}
	}
	b.Account.HasAPIKey = b.Account.APIKey != ""
	return b
}

// SanitizeBox strips sensitive fields for UI display.
func SanitizeBox(b Box) Box {
	b.Account.HasAPIKey = b.Account.APIKey != ""
	b.Account.APIKey = ""
	return b
}

func (s *Store) AllocateProxyPort() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	used := map[int]bool{}
	for _, b := range s.db.Boxes {
		if b.LocalProxyPort > 0 {
			used[b.LocalProxyPort] = true
		}
	}
	port := s.db.Settings.BaseProxyPort
	if port <= 1024 {
		port = 17890
	}
	for used[port] {
		port++
	}
	return port
}

func (s *Store) ListBoxes(sanitize bool) []Box {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Box, len(s.db.Boxes))
	for i, b := range s.db.Boxes {
		dec := s.decryptBox(b)
		if sanitize {
			out[i] = SanitizeBox(dec)
		} else {
			out[i] = dec
		}
	}
	return out
}

func (s *Store) GetBox(id string, sanitize bool) (Box, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, b := range s.db.Boxes {
		if b.ID == id {
			dec := s.decryptBox(b)
			if sanitize {
				return SanitizeBox(dec), nil
			}
			return dec, nil
		}
	}
	return Box{}, ErrNotFound
}

func (s *Store) UpsertBox(b Box) (Box, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if b.ID == "" {
		b.ID = "box-" + uuid.NewString()[:8]
	}
	if b.Status == "" {
		b.Status = "draft"
	}
	idx := -1
	for i, cur := range s.db.Boxes {
		if cur.ID == b.ID {
			idx = i
			break
		}
	}
	if idx >= 0 {
		prev := s.decryptBox(s.db.Boxes[idx])
		if b.Account.APIKey == "" {
			b.Account.APIKey = prev.Account.APIKey
		}
		b.CreatedAt = prev.CreatedAt
		b.UpdatedAt = now
	} else {
		b.CreatedAt = now
		b.UpdatedAt = now
	}
	enc, err := s.encryptBox(b)
	if err != nil {
		return Box{}, err
	}
	if idx >= 0 {
		s.db.Boxes[idx] = enc
	} else {
		s.db.Boxes = append(s.db.Boxes, enc)
	}
	if err := s.saveLocked(); err != nil {
		return Box{}, err
	}
	return s.decryptBox(enc), nil
}

func (s *Store) DeleteBox(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.db.Boxes {
		if b.ID == id {
			s.db.Boxes = append(s.db.Boxes[:i], s.db.Boxes[i+1:]...)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

// ---------- SSH Hosts ----------

func (s *Store) encryptHost(h SSHHost) (SSHHost, error) {
	var err error
	if h.Password != "" {
		if h.Password, err = s.vault.Encrypt(h.Password); err != nil {
			return h, err
		}
	}
	if h.PrivateKey != "" {
		if h.PrivateKey, err = s.vault.Encrypt(h.PrivateKey); err != nil {
			return h, err
		}
	}
	if h.Passphrase != "" {
		if h.Passphrase, err = s.vault.Encrypt(h.Passphrase); err != nil {
			return h, err
		}
	}
	return h, nil
}

func (s *Store) decryptHost(h SSHHost) SSHHost {
	if v, err := s.vault.Decrypt(h.Password); err == nil {
		h.Password = v
	}
	if v, err := s.vault.Decrypt(h.PrivateKey); err == nil {
		h.PrivateKey = v
	}
	if v, err := s.vault.Decrypt(h.Passphrase); err == nil {
		h.Passphrase = v
	}
	h.HasPassword = h.Password != ""
	h.HasPrivateKey = h.PrivateKey != ""
	h.HasPassphrase = h.Passphrase != ""
	return h
}

// SanitizeHost removes SSH credentials prior to API transmission.
func SanitizeHost(h SSHHost) SSHHost {
	h.HasPassword = h.Password != ""
	h.HasPrivateKey = h.PrivateKey != ""
	h.HasPassphrase = h.Passphrase != ""
	h.Password = ""
	h.PrivateKey = ""
	h.Passphrase = ""
	return h
}

func (s *Store) ListSSHHosts(sanitize bool) []SSHHost {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]SSHHost, len(s.db.SSHHosts))
	for i, h := range s.db.SSHHosts {
		dec := s.decryptHost(h)
		if sanitize {
			out[i] = SanitizeHost(dec)
		} else {
			out[i] = dec
		}
	}
	return out
}

func (s *Store) GetSSHHost(id string, sanitize bool) (SSHHost, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, h := range s.db.SSHHosts {
		if h.ID == id {
			dec := s.decryptHost(h)
			if sanitize {
				return SanitizeHost(dec), nil
			}
			return dec, nil
		}
	}
	return SSHHost{}, ErrNotFound
}

func (s *Store) UpsertSSHHost(h SSHHost) (SSHHost, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if h.ID == "" {
		h.ID = "ssh-" + uuid.NewString()[:8]
	}
	if h.Port <= 0 {
		h.Port = 22
	}
	if h.Username == "" {
		h.Username = "root"
	}
	if h.AuthType == "" {
		if h.PrivateKey != "" {
			h.AuthType = "key"
		} else {
			h.AuthType = "password"
		}
	}
	if h.SudoMode == "" {
		h.SudoMode = "auto"
	}
	if h.Status == "" {
		h.Status = "untested"
	}
	idx := -1
	for i, cur := range s.db.SSHHosts {
		if cur.ID == h.ID {
			idx = i
			break
		}
	}
	if idx >= 0 {
		prev := s.decryptHost(s.db.SSHHosts[idx])
		if h.Password == "" {
			h.Password = prev.Password
		}
		if h.PrivateKey == "" {
			h.PrivateKey = prev.PrivateKey
		}
		if h.Passphrase == "" {
			h.Passphrase = prev.Passphrase
		}
		if h.LastAudit == nil {
			h.LastAudit = prev.LastAudit
		}
		if len(h.Snapshots) == 0 {
			h.Snapshots = prev.Snapshots
		}
		if h.LastConnectedAt == nil {
			h.LastConnectedAt = prev.LastConnectedAt
		}
		h.CreatedAt = prev.CreatedAt
		h.UpdatedAt = now
	} else {
		h.CreatedAt = now
		h.UpdatedAt = now
	}
	enc, err := s.encryptHost(h)
	if err != nil {
		return SSHHost{}, err
	}
	if idx >= 0 {
		s.db.SSHHosts[idx] = enc
	} else {
		s.db.SSHHosts = append(s.db.SSHHosts, enc)
	}
	if err := s.saveLocked(); err != nil {
		return SSHHost{}, err
	}
	return s.decryptHost(enc), nil
}

func (s *Store) SaveSSHHostAudit(id string, report *AuditReport) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, h := range s.db.SSHHosts {
		if h.ID == id {
			now := time.Now().UTC()
			s.db.SSHHosts[i].LastAudit = report
			s.db.SSHHosts[i].Status = "online"
			s.db.SSHHosts[i].LastError = ""
			s.db.SSHHosts[i].LastConnectedAt = &now
			s.db.SSHHosts[i].UpdatedAt = now
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

func (s *Store) AppendSSHSnapshot(id string, rec RemediationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, h := range s.db.SSHHosts {
		if h.ID == id {
			rec.Log = vault.Redact(rec.Log)
			s.db.SSHHosts[i].Snapshots = append([]RemediationRecord{rec}, s.db.SSHHosts[i].Snapshots...)
			if len(s.db.SSHHosts[i].Snapshots) > 30 {
				s.db.SSHHosts[i].Snapshots = s.db.SSHHosts[i].Snapshots[:30]
			}
			s.db.SSHHosts[i].UpdatedAt = time.Now().UTC()
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

func (s *Store) MarkSnapshotRolledBack(hostID, snapshotID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, h := range s.db.SSHHosts {
		if h.ID == hostID {
			for j, snap := range h.Snapshots {
				if snap.SnapshotID == snapshotID {
					s.db.SSHHosts[i].Snapshots[j].RolledBack = true
					return s.saveLocked()
				}
			}
		}
	}
	return ErrNotFound
}

func (s *Store) DeleteSSHHost(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, h := range s.db.SSHHosts {
		if h.ID == id {
			s.db.SSHHosts = append(s.db.SSHHosts[:i], s.db.SSHHosts[i+1:]...)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

// ---------- Policy & Settings ----------

func (s *Store) GetExitPolicy() ExitPolicyConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := s.db.ExitPolicy
	cp.BlockedCountries = append([]string(nil), s.db.ExitPolicy.BlockedCountries...)
	cp.AllowedCountries = append([]string(nil), s.db.ExitPolicy.AllowedCountries...)
	return cp
}

func (s *Store) SaveExitPolicy(p ExitPolicyConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.MaxClockDriftSec <= 0 {
		p.MaxClockDriftSec = 5
	}
	s.db.ExitPolicy = p
	return s.saveLocked()
}

func (s *Store) GetSettings() AppSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db.Settings
}

func (s *Store) SaveSettings(cfg AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cfg.BaseProxyPort <= 1024 {
		cfg.BaseProxyPort = 17890
	}
	if cfg.GeoIPTimeoutSec <= 0 {
		cfg.GeoIPTimeoutSec = 12
	}
	s.db.Settings = cfg
	return s.saveLocked()
}

// ExportSanitizedDiagnostic returns a redacted snapshot of the entire database for troubleshooting.
func (s *Store) ExportSanitizedDiagnostic() map[string]any {
	return map[string]any{
		"exported_at":   time.Now().UTC(),
		"nodes":         s.ListNodes(true),
		"subscriptions": s.ListSubscriptions(),
		"boxes":         s.ListBoxes(true),
		"ssh_hosts":     s.ListSSHHosts(true),
		"exit_policy":   s.GetExitPolicy(),
		"settings":      s.GetSettings(),
		"activities":    s.ListActivities(100),
	}
}
