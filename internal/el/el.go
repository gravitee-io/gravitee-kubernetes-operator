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

package el

import (
	"fmt"
	"strings"
)

type Expression string

var False = Expression("false")

func Empty() Expression {
	return Expression("")
}

func (c Expression) Parenthesized() Expression {
	return "(" + c + ")"
}

func (c Expression) Closed() Expression {
	return "{" + c + "}"
}

func (c Expression) String() string {
	return string(c)
}

func (c Expression) And(other Expression) Expression {
	if c.IsEmpty() {
		return other
	}
	return c + " and " + other
}

func (c Expression) Or(other Expression) Expression {
	if c.IsEmpty() {
		return other
	}
	return c + " or " + other
}

func (c Expression) Format(args ...interface{}) Expression {
	return Expression(fmt.Sprintf(string(c), args...))
}

func (c Expression) Negated() Expression {
	return c.Equals(False).Parenthesized()
}

func (c Expression) Equals(other Expression) Expression {
	return c + " eq " + other
}

func (c Expression) Matches(other Expression) Expression {
	return c + " matches " + other
}

func (c Expression) IsEmpty() bool {
	return c == ""
}

// Literal escapes value for a single-quoted EL string literal: a quote is doubled. The template parser
// skips quoted literals when it looks for the closing brace, so braces and # inside one stay text.
func Literal(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

// TemplateLiteral escapes value for a policy setting the gateway renders as an EL template, such as a
// transform-headers value, so that it renders as value itself. The gateway reads an expression where a
// brace is followed, after optional spaces, by #, T or (: each brace is therefore followed by the
// expression {('')}, which renders empty, and no brace of value opens an expression.
func TemplateLiteral(value string) string {
	return strings.ReplaceAll(value, "{", "{{('')}")
}

// PathLiteral escapes value for a URL path the gateway renders as an EL template: its braces are percent
// encoded. A URL has no raw brace, and the gateway answers 500 to a redirect to one.
func PathLiteral(value string) string {
	return strings.NewReplacer("{", "%7B", "}", "%7D").Replace(value)
}
