// Package auth is the Auth service: accounts, credentials and sessions (ARC-1, ARC-2).
//
// Layers (ARC-6): transport → endpoint → service → repository. It never imports
// the TODO service; shared formats live in the contracts module (ARC-5).
package auth
