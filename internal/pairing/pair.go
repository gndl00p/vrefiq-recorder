// Package pairing implements the 6-digit pairing flow with the VrefIQ web app.
//
//	web app: shows code, e.g. 482917 (TTL 10 min)
//	Pi:      vrefiq-recorder pair 482917
//	         POSTs to /v1/recorders/pair {code}; receives device_token
//	         writes /etc/vrefiq/device.token (mode 0600, owned by root)
//
// The token is rotated annually and revocable from the web app for lost/stolen Pis.
package pairing

// TODO: HTTP client + token persistence with strict permissions.
