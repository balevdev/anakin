// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package domain

import "os"

func Home() string { return os.Getenv("HOME") }
