// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

// Package app holds one allowed and one forbidden import.
package app

import "github.com/balevdev/anakin/internal/kernel"

// Find returns the ID for a name.
func Find(name string) kernel.ID { return kernel.ID(name) }
