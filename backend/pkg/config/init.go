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

const secretKeyFilename = "secret.key"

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

	keyPath := filepath.Join(filepath.Dir(configPath), secretKeyFilename)
	if keyPath == configPath {
		return errors.B.Op(op).KindInvalidArgument().Text("configuration cannot be named secret.key").Build()
	}
	if err := ensureSecretKeyFile(keyPath); err != nil {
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

func ensureSecretKeyFile(path string) error {
	const op = "config.ensure_secret_key_file"
	if _, err := os.Lstat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.B.Op(op).Text("checking the encryption key file").Err(err).Build()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return errors.B.Op(op).Text("creating the encryption key directory").Err(err).Build()
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return errors.B.Op(op).Text("generating the encryption key").Err(err).Build()
	}
	encoded := base64.StdEncoding.EncodeToString(key[:]) + "\n"
	if err := createPrivateFile(path, []byte(encoded)); err != nil {
		return errors.B.Op(op).Text("writing the encryption key file").Err(err).Build()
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
	if err := file.Sync(); err != nil {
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
