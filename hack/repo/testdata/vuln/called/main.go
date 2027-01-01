// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func main() {
	fmt.Println(language.ParseAcceptLanguage("en"))
}
