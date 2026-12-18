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

package admission

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const templatingDeprecated = "%s: templating is deprecated. Use a secret provider."

// CompileAndValidateTemplate compiles the templates of obj in place. A template that does not resolve is
// a severe error; every field holding one is reported in a deprecation warning that names it.
func CompileAndValidateTemplate(ctx context.Context, obj client.Object) *errors.AdmissionErrors {
	errs := errors.NewAdmissionErrors()
	ctx, fields := template.WithFieldRecorder(ctx)
	if err := template.Compile(ctx, obj, false); err != nil {
		errs.AddSevere(err.Error())
		return errs
	}
	for _, field := range fields() {
		errs.AddWarningf(templatingDeprecated, field)
	}
	return errs
}
