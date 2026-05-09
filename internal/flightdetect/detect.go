// Package flightdetect implements the flight start/end state machine.
//
//	state: idle
//	  on: GS > 30 kt sustained 15 s   -> state: airborne (open new .gdl90 file)
//	state: airborne
//	  on: GS < 5 kt sustained 5 min   -> state: idle (close + flush file)
package flightdetect

// TODO: state machine + tunables (thresholds + dwell).
