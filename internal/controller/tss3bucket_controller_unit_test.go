package controller

import (
	"testing"
)

func TestNormalizeS3Endpoint(t *testing.T) {
	t.Run("rewrites cluster DNS for host run", func(t *testing.T) {
		t.Setenv("KUBERNETES_SERVICE_HOST", "")

		got, err := normalizeS3Endpoint("http://minio.minio.svc.cluster.local:9000")
		if err != nil {
			t.Fatalf("normalizeS3Endpoint() error = %v", err)
		}

		want := "http://127.0.0.1:9000"
		if got != want {
			t.Fatalf("normalizeS3Endpoint() = %q, want %q", got, want)
		}
	})

	t.Run("rewrites minio console port to api port", func(t *testing.T) {
		t.Setenv("KUBERNETES_SERVICE_HOST", "")

		got, err := normalizeS3Endpoint("http://minio.minio.svc.cluster.local:9001")
		if err != nil {
			t.Fatalf("normalizeS3Endpoint() error = %v", err)
		}

		want := "http://127.0.0.1:9000"
		if got != want {
			t.Fatalf("normalizeS3Endpoint() = %q, want %q", got, want)
		}
	})

	t.Run("keeps cluster DNS when running in cluster", func(t *testing.T) {
		t.Setenv("KUBERNETES_SERVICE_HOST", "10.0.0.1")

		got, err := normalizeS3Endpoint("http://minio.minio.svc.cluster.local:9000")
		if err != nil {
			t.Fatalf("normalizeS3Endpoint() error = %v", err)
		}

		want := "http://minio.minio.svc.cluster.local:9000"
		if got != want {
			t.Fatalf("normalizeS3Endpoint() = %q, want %q", got, want)
		}
	})

	t.Run("rejects invalid endpoint", func(t *testing.T) {
		t.Setenv("KUBERNETES_SERVICE_HOST", "")

		if _, err := normalizeS3Endpoint("minio:9000"); err == nil {
			t.Fatal("normalizeS3Endpoint() error = nil, want non-nil")
		}
	})
}

func TestRunningInCluster(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	if runningInCluster() {
		t.Fatal("runningInCluster() = true, want false")
	}

	t.Setenv("KUBERNETES_SERVICE_HOST", "10.0.0.1")
	if !runningInCluster() {
		t.Fatal("runningInCluster() = false, want true")
	}
}
