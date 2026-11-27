// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

package credentials

import (
	"bytes"
	"os"
	"os/exec"

	"github.com/go-errors/errors"
	"github.com/zalando/go-keyring"
)

// namespace is the keychain service under which this CLI stores per-project
// credentials and the access-token fallback. It is branded rather than the
// upstream "Supabase CLI" so this fork can be installed alongside the upstream
// byted-supabase-cli without the two overwriting each other's keychain entries.
const namespace = "ByteDance Supabase CLI"

var ErrNotSupported = errors.New("Keyring is not supported on WSL")

type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(project string) error
	DeleteAll() error
}

type KeyringStore struct{}

var StoreProvider Store = &KeyringStore{}

// Get retrieves the password for a project from the keyring.
func (ks *KeyringStore) Get(project string) (string, error) {
	if err := assertKeyringSupported(); err != nil {
		return "", err
	}
	val, err := keyring.Get(namespace, project)
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New(ErrNotSupported)
	} else if err != nil {
		return "", errors.Errorf("failed to load credentials: %w", err)
	}
	return val, nil
}

func (ks *KeyringStore) Set(project, password string) error {
	if err := assertKeyringSupported(); err != nil {
		return err
	}
	if err := keyring.Set(namespace, project, password); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return ErrNotSupported
		}
		return errors.Errorf("failed to set credentials: %w", err)
	}
	return nil
}

func (ks *KeyringStore) Delete(project string) error {
	if err := assertKeyringSupported(); err != nil {
		return err
	}
	if err := keyring.Delete(namespace, project); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return ErrNotSupported
		}
		return errors.Errorf("failed to delete credentials: %w", err)
	}
	return nil
}

func (ks *KeyringStore) DeleteAll() error {
	if err := assertKeyringSupported(); err != nil {
		return err
	}
	if err := keyring.DeleteAll(namespace); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return ErrNotSupported
		}
		return errors.Errorf("failed to delete all credentials in %s: %w", namespace, err)
	}
	return nil
}

func assertKeyringSupported() error {
	// Suggested check: https://github.com/microsoft/WSL/issues/423
	if f, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		if bytes.Contains(f, []byte("WSL")) || bytes.Contains(f, []byte("Microsoft")) {
			return errors.New(ErrNotSupported)
		}
	}
	return nil
}
