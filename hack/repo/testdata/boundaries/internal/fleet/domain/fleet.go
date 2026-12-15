// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

// Package domain belongs to another context.
package domain

// Cluster is a type the apps context must not reach.
type Cluster struct{ Name string }
