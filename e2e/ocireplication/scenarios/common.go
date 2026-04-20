// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Greenhouse contributors
// SPDX-License-Identifier: Apache-2.0

package scenarios

import "time"

// defaultTimeout allows for ZOT pull-through from ghcr.io which can take 60-90s on first access.
const defaultTimeout = 5 * time.Minute
