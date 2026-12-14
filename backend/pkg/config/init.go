package config

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/ArionMiles/expensor/backend/pkg/errors"
)

// InitNative creates a private configuration and encryption key for native installations.
func InitNative() error {
	const op = "config.init_native"

	path, _ := configFilePath()
	if strings.TrimSpace(path) == "" {
		return errors.B.Op(op).KindInvalidArgument().Text("a configuration path is required").Build()
	}
	configPath, err := filepath.Abs(path)
	if err != nil {
		return errors.B.Op(op).Text("resolving configuration path").Err(err).Build()
	}
	if info, err := os.Stat(configPath); err == nil {
		if !info.Mode().IsRegular() {
			return errors.B.Op(op).KindInvalidArgument().Text("configuration path is not a regular file").Build()
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.B.Op(op).Text("checking existing configuration").Err(err).Build()
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errors.B.Op(op).Text("creating configuration directory").Err(err).Build()
	}
	keyPath := filepath.Join(dir, "secret.key")
	if keyPath == configPath {
		return errors.B.Op(op).KindInvalidArgument().Text("configuration cannot be named secret.key").Build()
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return errors.B.Op(op).Text("generating encryption key").Err(err).Build()
	}
	encoded := base64.StdEncoding.EncodeToString(key[:]) + "\n"
	if err := createPrivateFile(keyPath, []byte(encoded)); err != nil {
		return errors.B.Op(op).Text("saving encryption key").Err(err).Build()
	}

	var settings bytes.Buffer
	if err := toml.NewEncoder(&settings).Encode(map[string]map[string]string{
		"security": {"secret_key_file": keyPath},
	}); err != nil {
		return errors.B.Op(op).Text("encoding configuration").Err(err).Build()
	}
	if err := createPrivateFile(configPath, settings.Bytes()); err != nil {
		return errors.B.Op(op).Text("saving configuration").Err(err).Build()
	}
	return nil
}

// createPrivateFile links a fully written file into place without replacing
// an existing file, including one created by a concurrent initializer.
func createPrivateFile(path string, contents []byte) error {
	if _, err := os.Lstat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".expensor-init-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Link(file.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}
