package config

import "os"

// KeycloakConfig is the staff Identity Provider (OIDC).
//
// Issuer is the value Keycloak puts in `iss`; it is pinned by KC_HOSTNAME.
// JWKSURL/TokenURL may differ from Issuer inside a container network (the
// public issuer vs. the internal service address).
type KeycloakConfig struct {
	Issuer       string
	JWKSURL      string
	TokenURL     string
	ClientID     string
	ClientSecret string
}

// loadKeycloak applies dev defaults so the API still loads when the env is not
// populated; every field can be overridden.
func loadKeycloak() KeycloakConfig {
	issuer := envOr("KEYCLOAK_ISSUER", "http://localhost:8081/realms/coffeeshop")
	cfg := KeycloakConfig{
		Issuer:       issuer,
		ClientID:     envOr("KEYCLOAK_CLIENT_ID", "coffeeshop-api"),
		ClientSecret: envOr("KEYCLOAK_CLIENT_SECRET", "coffeeshop-api-secret"),
	}
	cfg.JWKSURL = envOr("KEYCLOAK_JWKS_URL", issuer+"/protocol/openid-connect/certs")
	cfg.TokenURL = envOr("KEYCLOAK_TOKEN_URL", issuer+"/protocol/openid-connect/token")
	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
