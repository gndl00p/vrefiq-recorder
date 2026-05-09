// Package gdl90 decodes Stratux GDL90 frames received over UDP.
//
// Frames of interest:
//   - 0x00              Heartbeat
//   - 0x0a              Ownship Report (position, GPS alt, GS, track)
//   - 0x0b              Ownship Geometric Altitude
//   - 0x14              Traffic Report (ADS-B targets)
//   - 0x65 0x01         Stratux AHRS (pitch, roll, yaw, G-load, baro alt)
//   - 0x65 0x02         Stratux STATUS
package gdl90

// TODO: frame decode + CRC validation.
