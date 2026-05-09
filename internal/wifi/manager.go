// Package wifi manages known networks for auto-upload.
//
// Default install (Setup A) uses a USB WiFi dongle on wlan1 in client mode.
// We write /etc/wpa_supplicant/wpa_supplicant-wlan1.conf and reload via
// `wpa_cli -i wlan1 reconfigure`. wlan0 (Stratux AP) is never touched.
//
// Setup B (wlan0 dual AP+STA) and Setup C (scheduled mode-switch) covered in
// future revisions if Setup A is unavailable.
package wifi

// TODO: add/list/remove + wpa_supplicant config writer + reload.
