// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package app

import "github.com/balevdev/anakin/internal/kernel"

func Find(name string) kernel.ID { return kernel.ID(name) }
