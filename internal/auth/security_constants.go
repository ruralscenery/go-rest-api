package auth

import "github.com/danielgtaylor/huma/v2"

// ⭐️ REQUIRED_SECURITY: Used in huma.Operation structs to protect routes.
var RequiredSecurity = []map[string][]string{
	{
		"BearerAuth": {}, // References the key in SecuritySchemes
	},
}

// ⭐️ BEARER_AUTH_SCHEME: The definition used in the global configuration.
var BearerAuthScheme = map[string]*huma.SecurityScheme{
    "BearerAuth": { // The key must match the name used in RequiredSecurity
        Type:         "http",
        Scheme:       "bearer",
        BearerFormat: "JWT",
        Description:  "Enter the JWT token prefixed with 'Bearer ' (e.g., Bearer eyJhb...)",
    },
}