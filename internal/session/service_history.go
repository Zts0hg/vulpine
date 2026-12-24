package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

/*
serviceHistory records the prefix acknowledged by the service writer.
A process can stop between appending a message and replacing this file.
The normal record checks still apply to any extra bytes after that prefix.
*/
type serviceHistory struct {
	Session ID     `json:"session"`
	Bytes   int64  `json:"bytes"`
	SHA256  string `json:"sha256"`
}

func (s *StoredSession) checkServiceHistory() error {
	if s.Source != SOURCEService {
		return nil
	}
	path := filepath.Join(s.RootDir, "history.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return errors.New("service history checkpoint is unavailable")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var saved serviceHistory
	if json.Unmarshal(data, &saved) != nil || saved.Session != s.ID || saved.Bytes < 0 {
		return errors.New("invalid service history checkpoint")
	}
	log, err := os.Open(s.MessagesPath())
	if err != nil {
		return err
	}
	defer log.Close()
	h := sha256.New()
	if _, err := io.CopyN(h, log, saved.Bytes); err != nil || saved.SHA256 != hex.EncodeToString(h.Sum(nil)) {
		return errors.New("saved service history is incomplete or changed")
	}
	return nil
}

/* saveServiceHistory publishes a new checkpoint only after the log is durable. */
func (s *StoredSession) saveServiceHistory() error {
	if s.Source != SOURCEService {
		return nil
	}
	log, err := os.OpenFile(s.MessagesPath(), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	h := sha256.New()
	size, err := io.Copy(h, log)
	if err = errors.Join(err, log.Sync(), log.Close()); err != nil {
		return err
	}
	saved := serviceHistory{Session: s.ID, Bytes: size, SHA256: hex.EncodeToString(h.Sum(nil))}
	tmp, err := os.CreateTemp(s.RootDir, ".history-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(saved)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(s.RootDir, "history.json"))
}
