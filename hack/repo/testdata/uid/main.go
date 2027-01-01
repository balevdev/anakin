// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Getuid())
}
