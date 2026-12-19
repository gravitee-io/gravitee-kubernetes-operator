// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package k8s

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

const gatewayNameHashLength = 8

// GatewayResourceName is the name used for the objects generated for a Gateway, and for the labels that
// carry its name. A Gateway name can have 253 characters, a label value and a Service name 63: a longer
// name is cut and ends with a hash of the whole name. A shorter one is returned as is, because the
// selector of a Deployment is immutable, and so is the result of this function given back to it.
func GatewayResourceName(gatewayName string) string {
	if len(gatewayName) <= validation.DNS1035LabelMaxLength {
		return gatewayName
	}
	sum := sha256.Sum256([]byte(gatewayName))
	hash := hex.EncodeToString(sum[:])[:gatewayNameHashLength]
	start := gatewayName[:validation.DNS1035LabelMaxLength-gatewayNameHashLength-1]
	return strings.TrimRight(start, "-.") + "-" + hash
}
