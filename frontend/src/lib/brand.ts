// The product name users see. Stable identifiers (bundle ID, data folder,
// appcast URL, Homebrew cask token, backup format) keep the geda-clipboard
// spelling so existing installs keep their history and their updates.
export const APP_NAME = 'Copy That'

// Must match savefile.FileName in Go: the menu previews the name the Go side
// then writes, and a mismatch would show one name and save another.
export const SAVED_FILE_PREFIX = 'copy-that-'
