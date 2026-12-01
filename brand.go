package main

// appName is the product name users see in the tray, notifications and
// dialogs. Stable identifiers (bundle ID com.geda.clipboard, the
// geda-clipboard data folder, the appcast URL, the Homebrew cask token and the
// backup format) keep the old spelling on purpose: changing them would strand
// existing installs without their history or their updates. The bundle name
// comes from "name" and "info.productName" in wails.json, which must agree.
const appName = "Copy That"
