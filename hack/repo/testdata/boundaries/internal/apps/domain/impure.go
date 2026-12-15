// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

// Package domain does I/O, which domain packages must not.
package domain

import "os"

// Home reads the environment.
func Home() string { return os.Getenv("HOME") }
