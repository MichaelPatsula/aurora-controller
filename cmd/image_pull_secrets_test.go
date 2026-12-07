package cmd

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestShouldSkipNamespace(t *testing.T) {
	tests := []struct {
		name          string
		namespaceName string
		skipNamespace string
		want          bool
	}{
		{
			name:          "skips matching namespace",
			namespaceName: "aurora-system",
			skipNamespace: "aurora-system",
			want:          true,
		},
		{
			name:          "does not skip different namespace",
			namespaceName: "default",
			skipNamespace: "aurora-system",
			want:          false,
		},
		{
			name:          "does not skip when skipNamespace is empty",
			namespaceName: "aurora-system",
			skipNamespace: "",
			want:          false,
		},
		{
			name:          "does not skip when both are empty",
			namespaceName: "",
			skipNamespace: "",
			want:          false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldSkipNamespace(tc.namespaceName, tc.skipNamespace); got != tc.want {
				t.Fatalf("shouldSkipNamespace(%q, %q) = %v, want %v", tc.namespaceName, tc.skipNamespace, got, tc.want)
			}
		})
	}
}

func TestGenerateSecrets(t *testing.T) {
	t.Setenv("AURORA_SECRET_NAME", "regcred")
	t.Setenv("AURORA_SECRET_DOCKERCONFIGJSON", `{"auths":{"example.com":{"auth":"dXNlcjpwYXNz"}}}`)

	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "app-ns"}}
	secrets := generateSecrets(ns)

	if len(secrets) != 1 {
		t.Fatalf("expected 1 secret, got %d", len(secrets))
	}

	s := secrets[0]
	if s.Name != "regcred" {
		t.Errorf("secret Name = %q, want %q", s.Name, "regcred")
	}
	if s.Namespace != "app-ns" {
		t.Errorf("secret Namespace = %q, want %q", s.Namespace, "app-ns")
	}
	if s.Type != corev1.SecretTypeDockerConfigJson {
		t.Errorf("secret Type = %q, want %q", s.Type, corev1.SecretTypeDockerConfigJson)
	}
	if got := string(s.Data[".dockerconfigjson"]); got != `{"auths":{"example.com":{"auth":"dXNlcjpwYXNz"}}}` {
		t.Errorf("secret .dockerconfigjson = %q, want expected JSON", got)
	}
}
