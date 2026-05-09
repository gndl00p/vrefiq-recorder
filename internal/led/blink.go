// Package led drives the Stratux status LED for tactile feedback in the hangar.
//
// Patterns:
//   - 1 short blink     flight detected (start)
//   - 1 long blink      flight closed (end)
//   - 3 short blinks    upload completed
//   - 5 short blinks    pairing succeeded
//   - solid on briefly  error (paired but upload failed)
package led

// TODO: GPIO driver + pattern player.
