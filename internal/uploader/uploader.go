// Package uploader pushes completed flight files to VrefIQ via signed PUT to R2.
//
// Flow:
//  1. Periodic check: any unsynced .gdl90 files in /var/lib/vrefiq/flights?
//  2. Confirm internet reachability (DNS + HEAD https://vrefiq.com/health).
//  3. Request a signed R2 PUT URL from /v1/uploads/sign with device token.
//  4. PUT the file body. On 200, mark synced (rename to .synced).
//  5. POST /v1/uploads/complete with object key + flight metadata.
package uploader

// TODO: implementation.
