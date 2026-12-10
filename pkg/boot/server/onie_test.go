// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/require"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	fcintapi "go.githedgehog.com/fabric/api/fcint/v1alpha1"
	"go.githedgehog.com/fabric/api/meta"
	"go.githedgehog.com/fabric/pkg/boot"
	ni "go.githedgehog.com/fabric/pkg/boot/nosinstall"
	"go.githedgehog.com/fabric/pkg/ctrl"
	corev1 "k8s.io/api/core/v1"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"oras.land/oras-go/v2/registry/remote/auth"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestHandleONIEInstallError(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, agentapi.AddToScheme(scheme))
	require.NoError(t, fcintapi.AddToScheme(scheme))

	// the agent isn't there yet
	kube := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&fcintapi.SwitchBoot{}).
		WithIndex(&fcintapi.SwitchBoot{}, switchBootSerialField, indexSwitchBootSerial).
		WithIndex(&fcintapi.SwitchBoot{}, switchBootMACField, indexSwitchBootMAC).
		WithObjects(&fcintapi.SwitchBoot{
			Name: "leaf-1", Namespace: kmetav1.NamespaceDefault,
			Spec: fcintapi.SwitchBootSpec{Serial: "sn-0001"},
		}).Build()

	svc := &service{kube: kube, boots: kube, bootAttempts: make(chan func(), bootAttemptQueue)}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, ni.OnieURLSuffix, nil)
	req.Header.Set("Onie-Arch", "x86_64")
	req.Header.Set("Onie-Operation", "os-install")
	req.Header.Set("Onie-Serial-Number", "SN-0001")
	rec := httptest.NewRecorder()

	middleware.ClientIPFromRemoteAddr(http.HandlerFunc(svc.handleONIE)).ServeHTTP(rec, req)
	processBootAttempts(svc)

	require.Equal(t, http.StatusNotFound, rec.Code)
	requireLastBootAttempt(t, kube, fcintapi.SwitchBootAttemptTypeONIE, fcintapi.SwitchBootAttemptResultError)
}

func TestPreCacheBackground(t *testing.T) {
	const nosRepo, onieRepo = "127.0.0.1:1/fabric/cumulus", "127.0.0.1:1/fabric/onie"
	svc := &service{
		cfg: &boot.ServerConfig{
			NOSRepos:             map[meta.NOSType]string{meta.NOSTypeCumulusMlx: nosRepo},  //nolint:exhaustive
			NOSVersions:          map[meta.NOSType]string{meta.NOSTypeCumulusMlx: "5.18.0"}, //nolint:exhaustive
			ONIERepos:            map[string]string{"x86_64-test-r0": onieRepo},
			ONIEPlatformVersions: map[string]string{"x86_64-test-r0": "v1"},
		},
		cacheDir: t.TempDir(),
	}

	// a listed version without a repo is a config error
	svc.cfg.NOSVersions[meta.NOSTypeCumulusVX] = "5.16.5"
	require.ErrorContains(t, svc.preCacheBackground(t.Context()), "NOS repo not found")
	delete(svc.cfg.NOSVersions, meta.NOSTypeCumulusVX)

	// everything is cached already, so nothing is downloaded from the unreachable repos
	cacheTestFile(t, svc, nosRepo, "5.18.0")
	cacheTestFile(t, svc, onieRepo, "v1")
	require.NoError(t, svc.preCacheBackground(t.Context()))
}

func TestHandleONIEUpdate(t *testing.T) {
	const onieRepo = "127.0.0.1:1/fabric/onie"
	svc := &service{
		cfg: &boot.ServerConfig{
			ONIERepos:            map[string]string{"x86_64-test-r0": onieRepo},
			ONIEPlatformVersions: map[string]string{"x86_64-test-r0": "v1"},
		},
		cacheDir: t.TempDir(),
	}
	cacheTestFile(t, svc, onieRepo, "v1")

	update := func(machine string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, ni.OnieURLSuffix, nil)
		req.Header.Set("Onie-Arch", "x86_64")
		req.Header.Set("Onie-Operation", "onie-update")
		req.Header.Set("Onie-Machine", machine)
		req.Header.Set("Onie-Machine-Rev", "0")
		rec := httptest.NewRecorder()

		svc.handleONIE(rec, req)

		return rec
	}

	rec := update("test")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "data", rec.Body.String())

	rec = update("unknown")
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Empty(t, rec.Body.String())
}

// newPreCacheRetryService has the NOS failing to download from the unreachable repo and the ONIE updater cached already,
// waiting gets a signal once pre-caching waits to retry and sending to retry ends the wait
func newPreCacheRetryService(t *testing.T) (*service, string, chan time.Time, chan struct{}) {
	t.Helper()

	const nosRepo, onieRepo = "127.0.0.1:1/fabric/cumulus", "127.0.0.1:1/fabric/onie"
	retry, waiting := make(chan time.Time), make(chan struct{}, 1)
	svc := &service{
		cfg: &boot.ServerConfig{
			NOSRepos:             map[meta.NOSType]string{meta.NOSTypeCumulusMlx: nosRepo},  //nolint:exhaustive
			NOSVersions:          map[meta.NOSType]string{meta.NOSTypeCumulusMlx: "5.18.0"}, //nolint:exhaustive
			ONIERepos:            map[string]string{"x86_64-test-r0": onieRepo},
			ONIEPlatformVersions: map[string]string{"x86_64-test-r0": "v1"},
		},
		cacheDir:     t.TempDir(),
		orasClient:   &auth.Client{},
		downloadLock: &sync.Mutex{},
		preCacheRetryAfter: func(time.Duration) <-chan time.Time {
			waiting <- struct{}{}

			return retry
		},
	}

	cacheTestFile(t, svc, onieRepo, "v1")

	return svc, nosRepo, retry, waiting
}

func cacheTestFile(t *testing.T, svc *service, repo, version string) {
	t.Helper()

	cached := filepath.Join(svc.cacheDir, getCacheName(repo, version))
	require.NoError(t, os.MkdirAll(cached, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cached, "file"), []byte("data"), 0o600))
}

func TestPreCacheBackgroundRetry(t *testing.T) {
	svc, nosRepo, retry, waiting := newPreCacheRetryService(t)

	done := make(chan error, 1)
	go func() { done <- svc.preCacheBackground(t.Context()) }()

	// the NOS failed but didn't stop the pre-caching, e.g. it's uploaded later
	<-waiting
	cacheTestFile(t, svc, nosRepo, "5.18.0")
	retry <- time.Now()

	require.NoError(t, <-done)
}

func TestPreCacheBackgroundCancel(t *testing.T) {
	svc, _, _, waiting := newPreCacheRetryService(t)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- svc.preCacheBackground(ctx) }()

	<-waiting
	cancel()

	require.ErrorIs(t, <-done, context.Canceled)
}

func TestHandleONIEInstallCumulus(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, agentapi.AddToScheme(scheme))
	require.NoError(t, fcintapi.AddToScheme(scheme))

	kube := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&fcintapi.SwitchBoot{}).
		WithIndex(&fcintapi.SwitchBoot{}, switchBootSerialField, indexSwitchBootSerial).
		WithIndex(&fcintapi.SwitchBoot{}, switchBootMACField, indexSwitchBootMAC).
		WithObjects(
			&fcintapi.SwitchBoot{
				Name: "leaf-1", Namespace: kmetav1.NamespaceDefault,
				Spec: fcintapi.SwitchBootSpec{Serial: "sn-0001", NOSType: meta.NOSTypeCumulusMlx, AgentVersion: "v1.2.3"},
			},
			&agentapi.Agent{Name: "leaf-1", Namespace: kmetav1.NamespaceDefault},
			&corev1.Secret{
				Name: ctrl.AgentKubeconfigSecret("leaf-1"), Namespace: kmetav1.NamespaceDefault,
				Data: map[string][]byte{ctrl.AgentKubeconfigKey: []byte("kubeconfig")},
			},
		).Build()

	const nosRepo = "127.0.0.1:1/fabric/cumulus"
	svc := &service{
		cfg: &boot.ServerConfig{
			NOSRepos:    map[meta.NOSType]string{meta.NOSTypeCumulusMlx: nosRepo},  //nolint:exhaustive
			NOSVersions: map[meta.NOSType]string{meta.NOSTypeCumulusMlx: "5.18.0"}, //nolint:exhaustive
		},
		kube:         kube,
		boots:        kube,
		cacheDir:     t.TempDir(),
		bootAttempts: make(chan func(), bootAttemptQueue),
	}
	install := func() *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, ni.OnieURLSuffix, nil)
		req.Header.Set("Onie-Arch", "x86_64")
		req.Header.Set("Onie-Operation", "os-install")
		req.Header.Set("Onie-Serial-Number", "SN-0001")
		rec := httptest.NewRecorder()

		middleware.ClientIPFromRemoteAddr(http.HandlerFunc(svc.handleONIE)).ServeHTTP(rec, req)
		processBootAttempts(svc)

		return rec
	}

	// e.g. a user-provided NOS that isn't uploaded yet
	rec := install()
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	require.Equal(t, nosRetryAfter, rec.Header().Get("Retry-After"))
	require.Empty(t, rec.Body.String())
	requireLastBootAttempt(t, kube, fcintapi.SwitchBootAttemptTypeONIE, fcintapi.SwitchBootAttemptResultNOSUnavailable)

	cached := filepath.Join(svc.cacheDir, getCacheName(nosRepo, "5.18.0"))
	require.NoError(t, os.MkdirAll(cached, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cached, "cumulus-linux.bin"), []byte("signed installer"), 0o600))

	rec = install()
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "signed installer", rec.Body.String())
	requireLastBootAttempt(t, kube, fcintapi.SwitchBootAttemptTypeONIE, fcintapi.SwitchBootAttemptResultServed)
}
