// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package app

import "github.com/balevdev/anakin/internal/fleet/domain"

func ClusterName(c domain.Cluster) string { return c.Name }
