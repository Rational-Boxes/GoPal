// Package sdk is the contract between the Gopal host and its modules (doc 03 §4).
//
// Every exported identifier here is part of the module ABI: changing this package changes
// the ABI fingerprint, and every module must be rebuilt. The Stage 1 API skeleton fills it in.
package sdk

// APIVersion is the SDK contract version recorded in module manifests.
const APIVersion = "0.0.0-dev"

// DrupalVersion is \Drupal::VERSION: the Drupal release whose behaviour Gopal reproduces.
const DrupalVersion = "11.4.14"
