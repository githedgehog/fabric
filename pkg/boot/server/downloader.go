// Copyright 2023 Hedgehog
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content/file"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
	"oras.land/oras-go/v2/registry/remote/retry"
)

func newORASClient(credsPath, caPath string) (*auth.Client, error) {
	storeOpts := credentials.StoreOptions{}
	credStore, err := credentials.NewStore(credsPath, storeOpts)
	if err != nil {
		return nil, fmt.Errorf("creating docker credential store for %s: %w", credsPath, err)
	}

	ca, err := os.ReadFile(caPath)
	if err != nil {
		return nil, fmt.Errorf("reading CA cert %s: %w", caPath, err)
	}

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(ca) {
		return nil, fmt.Errorf("appending CA cert to rootCAs: %w", err)
	}

	baseTransport := http.DefaultTransport.(*http.Transport).Clone()
	baseTransport.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: false,
		RootCAs:            rootCAs,
	}

	return &auth.Client{
		Client: &http.Client{
			Transport: retry.NewTransport(baseTransport),
		},
		Cache:      auth.DefaultCache,
		Credential: credentials.Credential(credStore),
	}, nil
}

func (svc *service) getCachedOrDownload(ctx context.Context, repo, version string, download bool) (string, error) {
	cacheName := getCacheName(repo, version)
	cachePath := filepath.Join(svc.cacheDir, cacheName)

	if _, err := os.Stat(cachePath); err != nil { //nolint:gosec // the cache name has no path separators
		if download && errors.Is(err, os.ErrNotExist) {
			if err := svc.downloadFiles(ctx, svc.cacheDir, cacheName, repo, version); err != nil {
				return "", fmt.Errorf("downloading files: %w", err)
			}
		} else {
			return "", fmt.Errorf("stat %s: %w", cachePath, err)
		}
	}

	entries, err := os.ReadDir(cachePath)
	if err != nil {
		return "", fmt.Errorf("reading dir %s: %w", cachePath, err)
	}

	if len(entries) == 0 {
		return "", fmt.Errorf("empty cache dir %s", cachePath) //nolint:err113
	}
	if len(entries) > 1 {
		return "", fmt.Errorf("multiple entries in cache dir %s", cachePath) //nolint:err113
	}

	return filepath.Join(cachePath, entries[0].Name()), nil
}

// preCacheAttempt bounds a single download, so a stalled one is retried later instead of blocking the rest while
// holding the download lock
func (svc *service) preCacheAttempt(ctx context.Context, repo, version string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if _, err := svc.getCachedOrDownload(ctx, repo, version, true); err != nil {
		return err
	}

	return nil
}

func (svc *service) downloadFiles(ctx context.Context, cacheDir, cacheName, ref, tag string) error {
	// TODO need a per-cache lock, move downloadLock back to downloadFiles
	svc.downloadLock.Lock()
	defer svc.downloadLock.Unlock()

	slog.Info("Downloading files", "ref", ref, "tag", tag)

	tmp, err := os.MkdirTemp(cacheDir, "download-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tmp)

	fs, err := file.New(tmp)
	if err != nil {
		return fmt.Errorf("creating oras file store %s: %w", tmp, err)
	}
	defer fs.Close()

	repo, err := remote.NewRepository(ref)
	if err != nil {
		return fmt.Errorf("creating oras remote repo %s: %w", ref, err)
	}

	repo.Client = svc.orasClient

	_, err = oras.Copy(ctx, repo, tag, fs, "", oras.CopyOptions{
		Concurrency: 1,
	})
	if err != nil {
		return fmt.Errorf("downloading files from %s:%s: %w", ref, tag, err)
	}

	cachePath := filepath.Join(cacheDir, cacheName)
	if err := os.Rename(tmp, cachePath); err != nil { //nolint:gosec // the cache name has no path separators
		return fmt.Errorf("moving %s to %s: %w", tmp, cachePath, err)
	}

	slog.Info("Downloaded files", "ref", ref, "tag", tag)

	return nil
}

func getCacheName(ref, tag string) string {
	res := ref + "@" + tag
	res = strings.TrimPrefix(res, "https://")
	res = strings.TrimPrefix(res, "http://")
	res = strings.ReplaceAll(res, "/", "_")
	res = strings.ReplaceAll(res, ":", "_")

	return res
}
