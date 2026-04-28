// Package auth wraps the Azure DevOps authorization header.
//
// Two strategies are supported:
//   - PAT (Basic auth) when a personal access token is provided via
//     DEVOPS_PAT env var or the config file.
//   - OAuth (Bearer) via azidentity.DefaultAzureCredential, which transparently
//     reuses any existing Microsoft login from az CLI, Az PowerShell, Visual
//     Studio, VS Code, or azd. No app registration required.
package auth

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"

	"devops/internal/config"
)

// Azure DevOps' well-known OAuth resource ID — the same constant Microsoft uses
// for all DevOps OAuth integrations.
const azureDevOpsScope = "499b84ac-1321-427f-aa17-267ca6975798/.default"

// Provider produces the value of the HTTP `Authorization` header.
type Provider interface {
	Header(ctx context.Context) (string, error)
	Mode() string
}

// NewProvider picks an auth strategy based on what is configured.
// Priority: DEVOPS_PAT env var → config.PersonalAccessToken → OAuth (azidentity).
func NewProvider(cfg *config.Config) (Provider, error) {
	if pat := os.Getenv("DEVOPS_PAT"); pat != "" {
		return &PATProvider{pat: pat}, nil
	}
	if cfg.PersonalAccessToken != "" {
		return &PATProvider{pat: cfg.PersonalAccessToken}, nil
	}
	return NewOAuthProvider()
}

// --- PAT (Basic auth) ---

type PATProvider struct {
	pat string
}

func (p *PATProvider) Header(_ context.Context) (string, error) {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(":"+p.pat)), nil
}

func (p *PATProvider) Mode() string { return "pat" }

// --- OAuth (Bearer via azidentity) ---

type OAuthProvider struct {
	cred azcore.TokenCredential

	mu     sync.Mutex
	cached *azcore.AccessToken
}

func NewOAuthProvider() (*OAuthProvider, error) {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize OAuth credential: %w", err)
	}
	return &OAuthProvider{cred: cred}, nil
}

func (p *OAuthProvider) Header(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Reuse the cached token if it still has plenty of life left.
	if p.cached != nil && time.Until(p.cached.ExpiresOn) > 5*time.Minute {
		return "Bearer " + p.cached.Token, nil
	}

	token, err := p.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{azureDevOpsScope},
	})
	if err != nil {
		return "", fmt.Errorf(
			"failed to acquire OAuth token: %w\n\n"+
				"Sign in to Microsoft via any of these and re-run:\n"+
				"  - Azure CLI:        az login\n"+
				"  - Az PowerShell:    Connect-AzAccount\n"+
				"  - Azure Dev CLI:    azd auth login\n"+
				"  - Visual Studio / VS Code: sign in to your Microsoft account\n\n"+
				"Or set DEVOPS_PAT to use a personal access token instead.",
			err,
		)
	}
	p.cached = &token
	return "Bearer " + token.Token, nil
}

func (p *OAuthProvider) Mode() string { return "oauth" }
