// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"fmt"
	"strconv"
	"strings"
)

// Plural categories, in the order CLDR lists them and in which their
// forms appear in a PO file (msgstr[0], msgstr[1], ...).
var categoryOrder = []string{"zero", "one", "two", "few", "many", "other"}

// cldrRules are CLDR's cardinal plural rules (version 46) for whole
// numbers, by language. Languages missing here have one form. The rules
// for decimals and compact numbers ("1.5 million") are left out: a
// translation picks its form from a count of things.
var cldrRules = map[string]map[string]string{
	// one: n = 1
	"en": {"one": "i = 1 and v = 0"}, "de": {"one": "i = 1 and v = 0"},
	"nl": {"one": "i = 1 and v = 0"}, "sv": {"one": "i = 1 and v = 0"},
	"da": {"one": "n = 1 or t != 0 and i = 0,1"}, "nb": {"one": "n = 1"},
	"nn": {"one": "n = 1"}, "fi": {"one": "i = 1 and v = 0"},
	"et": {"one": "i = 1 and v = 0"}, "el": {"one": "n = 1"},
	"hu": {"one": "n = 1"}, "tr": {"one": "n = 1"}, "bg": {"one": "n = 1"},
	"it": {"one": "i = 1 and v = 0"}, "es": {"one": "n = 1"},
	"ca": {"one": "i = 1 and v = 0"}, "gl": {"one": "i = 1 and v = 0"},
	"eu": {"one": "n = 1"}, "sw": {"one": "i = 1 and v = 0"},
	"ur": {"one": "i = 1 and v = 0"}, "az": {"one": "n = 1"},
	"ka": {"one": "n = 1"}, "kk": {"one": "n = 1"}, "uz": {"one": "n = 1"},
	"af": {"one": "n = 1"}, "sq": {"one": "n = 1"}, "ta": {"one": "n = 1"},
	"te": {"one": "n = 1"}, "ml": {"one": "n = 1"}, "mn": {"one": "n = 1"},
	"ne": {"one": "n = 1"},
	// one: 0 and 1
	"fr":    {"one": "i = 0,1"},
	"pt":    {"one": "i = 0..1"},
	"pt-PT": {"one": "i = 1 and v = 0"},
	"hi":    {"one": "i = 0 or n = 1"}, "bn": {"one": "i = 0 or n = 1"},
	"fa": {"one": "i = 0 or n = 1"}, "gu": {"one": "i = 0 or n = 1"},
	"kn": {"one": "i = 0 or n = 1"}, "mr": {"one": "n = 1"},
	"hy":  {"one": "i = 0,1"},
	"is":  {"one": "t = 0 and i % 10 = 1 and i % 100 != 11 or t % 10 = 1 and t % 100 != 11"},
	"mk":  {"one": "v = 0 and i % 10 = 1 and i % 100 != 11 or f % 10 = 1 and f % 100 != 11"},
	"fil": {"one": "v = 0 and i = 1,2,3 or v = 0 and i % 10 != 4,6,9 or v != 0 and f % 10 != 4,6,9"},
	"si":  {"one": "n = 0,1 or i = 0 and f = 1"},
	// Slavic and Baltic languages
	"ru": {
		"one":  "v = 0 and i % 10 = 1 and i % 100 != 11",
		"few":  "v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many": "v = 0 and i % 10 = 0 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 11..14",
	},
	"uk": {
		"one":  "v = 0 and i % 10 = 1 and i % 100 != 11",
		"few":  "v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many": "v = 0 and i % 10 = 0 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 11..14",
	},
	"be": {
		"one":  "n % 10 = 1 and n % 100 != 11",
		"few":  "n % 10 = 2..4 and n % 100 != 12..14",
		"many": "n % 10 = 0 or n % 10 = 5..9 or n % 100 = 11..14",
	},
	"pl": {
		"one":  "i = 1 and v = 0",
		"few":  "v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many": "v = 0 and i != 1 and i % 10 = 0..1 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 12..14",
	},
	"cs": {"one": "i = 1 and v = 0", "few": "i = 2..4 and v = 0", "many": "v != 0"},
	"sk": {"one": "i = 1 and v = 0", "few": "i = 2..4 and v = 0", "many": "v != 0"},
	"hr": {
		"one": "v = 0 and i % 10 = 1 and i % 100 != 11 or f % 10 = 1 and f % 100 != 11",
		"few": "v = 0 and i % 10 = 2..4 and i % 100 != 12..14 or f % 10 = 2..4 and f % 100 != 12..14",
	},
	"sr": {
		"one": "v = 0 and i % 10 = 1 and i % 100 != 11 or f % 10 = 1 and f % 100 != 11",
		"few": "v = 0 and i % 10 = 2..4 and i % 100 != 12..14 or f % 10 = 2..4 and f % 100 != 12..14",
	},
	"bs": {
		"one": "v = 0 and i % 10 = 1 and i % 100 != 11 or f % 10 = 1 and f % 100 != 11",
		"few": "v = 0 and i % 10 = 2..4 and i % 100 != 12..14 or f % 10 = 2..4 and f % 100 != 12..14",
	},
	"sl": {
		"one": "v = 0 and i % 100 = 1",
		"two": "v = 0 and i % 100 = 2",
		"few": "v = 0 and i % 100 = 3..4 or v != 0",
	},
	"lt": {
		"one":  "n % 10 = 1 and n % 100 != 11..19",
		"few":  "n % 10 = 2..9 and n % 100 != 11..19",
		"many": "f != 0",
	},
	"lv": {
		"zero": "n % 10 = 0 or n % 100 = 11..19 or v = 2 and f % 100 = 11..19",
		"one":  "n % 10 = 1 and n % 100 != 11 or v = 2 and f % 10 = 1 and f % 100 != 11 or v != 2 and f % 10 = 1",
	},
	"ro": {"one": "i = 1 and v = 0", "few": "v != 0 or n = 0 or n != 1 and n % 100 = 1..19"},
	// Semitic and Celtic languages
	"ar": {
		"zero": "n = 0", "one": "n = 1", "two": "n = 2",
		"few": "n % 100 = 3..10", "many": "n % 100 = 11..99",
	},
	"he": {"one": "i = 1 and v = 0 or i = 0 and v != 0", "two": "i = 2 and v = 0"},
	"mt": {
		"one": "n = 1", "two": "n = 2",
		"few": "n = 0 or n % 100 = 3..10", "many": "n % 100 = 11..19",
	},
	"ga": {"one": "n = 1", "two": "n = 2", "few": "n = 3..6", "many": "n = 7..10"},
	"cy": {"zero": "n = 0", "one": "n = 1", "two": "n = 2", "few": "n = 3", "many": "n = 6"},
	"gd": {"one": "n = 1,11", "two": "n = 2,12", "few": "n = 3..10,13..19"},
	"br": {
		"one":  "n % 10 = 1 and n % 100 != 11,71,91",
		"two":  "n % 10 = 2 and n % 100 != 12,72,92",
		"few":  "n % 10 = 3..4,9 and n % 100 != 10..19,70..79,90..99",
		"many": "n != 0 and n % 1000000 = 0",
	},
}

// PluralRule picks a plural form for a count.
type PluralRule struct {
	// Forms is the number of forms (nplurals).
	Forms int
	// Categories names each form, such as "one" and "other"; empty for
	// a rule read from a Plural-Forms header.
	Categories []string
	pick       func(n int) int
	expr       string
}

// Form returns the index of the form for n, from 0 to Forms-1.
func (r PluralRule) Form(n int) int {
	if r.pick == nil {
		return 0
	}
	f := r.pick(n)
	if f < 0 || f >= r.Forms {
		return r.Forms - 1
	}
	return f
}

// PluralForms returns the rule as a Plural-Forms header value.
func (r PluralRule) PluralForms() string {
	e := r.expr
	if e == "" {
		e = "0"
	}
	return fmt.Sprintf("nplurals=%d; plural=%s;", r.Forms, e)
}

// CLDRPlural returns CLDR's plural rule for a language tag, such as
// "ar" or "pt-PT". Unknown languages get one form.
func CLDRPlural(lang string) PluralRule {
	lang = Normalize(lang)
	rules, ok := cldrRules[lang]
	if !ok {
		base, _, _ := strings.Cut(lang, "-")
		rules = cldrRules[base]
	}
	var cats []string
	var conds []cldrCond
	for _, c := range categoryOrder[:5] {
		if src, ok := rules[c]; ok {
			cond, err := parseCLDR(src)
			if err != nil {
				panic("i18n: bad CLDR rule " + c + ": " + err.Error())
			}
			cats = append(cats, c)
			conds = append(conds, cond)
		}
	}
	// Leave out categories that no whole number reaches, such as
	// Russian "other" or Czech "many", which only decimals do: PO files
	// count forms for whole numbers, as gettext's do.
	used := make([]bool, len(conds)+1)
	pick := func(n int) int {
		for i, c := range conds {
			if c.eval(n) {
				return i
			}
		}
		return len(conds)
	}
	for n := 0; n <= 20000; n++ {
		used[pick(n)] = true
	}
	for _, n := range []int{100000, 1000000, 1000001, 10000000} {
		used[pick(n)] = true
	}
	var keptCats []string
	var keptConds []cldrCond
	for i, c := range conds {
		if used[i] {
			keptCats = append(keptCats, cats[i])
			keptConds = append(keptConds, c)
		}
	}
	if used[len(conds)] {
		keptCats = append(keptCats, "other")
	} else {
		// The last kept category takes every number left.
		keptConds = keptConds[:len(keptConds)-1]
	}
	cats, conds = keptCats, keptConds
	r := PluralRule{Forms: len(cats), Categories: cats}
	if len(conds) == 0 {
		return r
	}
	r.pick = func(n int) int {
		if n < 0 {
			n = -n
		}
		for i, c := range conds {
			if c.eval(n) {
				return i
			}
		}
		return len(conds)
	}
	// The same rule as a C expression for the Plural-Forms header.
	var e strings.Builder
	for i, c := range conds {
		if len(conds) == 1 {
			fmt.Fprintf(&e, "%s ? 0 : 1", paren(c.c()))
			break
		}
		fmt.Fprintf(&e, "%s ? %d : ", paren(c.c()), i)
	}
	if len(conds) > 1 {
		e.WriteString(strconv.Itoa(len(conds)))
	}
	r.expr = e.String()
	// Simplify the common rules to the forms gettext users know.
	switch r.expr {
	case "(n == 1) ? 0 : 1":
		r.expr = "(n != 1)"
	case "(n == 0 || n == 1) ? 0 : 1", "(n >= 0 && n <= 1) ? 0 : 1":
		r.expr = "(n > 1)"
	}
	return r
}

// paren puts s in parentheses unless it already is in one pair.
func paren(s string) string {
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		depth := 0
		for i, r := range s {
			switch r {
			case '(':
				depth++
			case ')':
				depth--
			}
			if depth == 0 && i < len(s)-1 {
				return "(" + s + ")"
			}
		}
		return s
	}
	return "(" + s + ")"
}

// A CLDR condition for whole numbers: or of ands of relations.
type cldrCond [][]cldrRel

type cldrRel struct {
	operand byte // n, i, v, w, f, t, e, c
	mod     int
	negate  bool
	ranges  [][2]int
}

func (c cldrCond) eval(n int) bool {
	for _, and := range c {
		ok := true
		for _, r := range and {
			if !r.eval(n) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func (r cldrRel) value(n int) int {
	switch r.operand {
	case 'n', 'i':
		return n
	}
	return 0 // v, w, f, t, e, c are zero for whole numbers
}

func (r cldrRel) eval(n int) bool {
	v := r.value(n)
	if r.mod != 0 {
		v %= r.mod
	}
	in := false
	for _, rg := range r.ranges {
		if v >= rg[0] && v <= rg[1] {
			in = true
			break
		}
	}
	return in != r.negate
}

// c writes the condition in C syntax with n for the count. Operands that
// are always zero for whole numbers become constants.
func (c cldrCond) c() string {
	var ors []string
	for _, and := range c {
		var ands []string
		constFalse := false
		for _, r := range and {
			s, k := r.c()
			switch k {
			case 1: // always true
				continue
			case 0:
				constFalse = true
			}
			ands = append(ands, s)
		}
		if constFalse {
			continue
		}
		switch len(ands) {
		case 0:
			return "1"
		case 1:
			ors = append(ors, ands[0])
		default:
			ors = append(ors, strings.Join(ands, " && "))
		}
	}
	if len(ors) == 0 {
		return "0"
	}
	if len(ors) > 1 {
		for i, o := range ors {
			if strings.Contains(o, "&&") {
				ors[i] = "(" + o + ")"
			}
		}
	}
	return strings.Join(ors, " || ")
}

// c returns the relation in C and 1 if it always holds, 0 if it never
// does, -1 otherwise.
func (r cldrRel) c() (string, int) {
	if r.operand != 'n' && r.operand != 'i' {
		if r.eval(0) {
			return "", 1
		}
		return "", 0
	}
	x := "n"
	if r.mod != 0 {
		x = "n % " + strconv.Itoa(r.mod)
	}
	var parts []string
	for _, rg := range r.ranges {
		if rg[0] == rg[1] {
			op := "=="
			if r.negate {
				op = "!="
			}
			parts = append(parts, fmt.Sprintf("%s %s %d", x, op, rg[0]))
		} else if r.negate {
			parts = append(parts, fmt.Sprintf("(%s < %d || %s > %d)", x, rg[0], x, rg[1]))
		} else {
			parts = append(parts, fmt.Sprintf("%s >= %d && %s <= %d", x, rg[0], x, rg[1]))
		}
	}
	if r.negate {
		return strings.Join(parts, " && "), -1
	}
	if len(parts) == 1 {
		return parts[0], -1
	}
	for i, p := range parts {
		if strings.Contains(p, "&&") {
			parts[i] = "(" + p + ")"
		}
	}
	return "(" + strings.Join(parts, " || ") + ")", -1
}

func parseCLDR(src string) (cldrCond, error) {
	var cond cldrCond
	for _, orPart := range strings.Split(src, " or ") {
		var and []cldrRel
		for _, rel := range strings.Split(orPart, " and ") {
			r, err := parseRel(strings.TrimSpace(rel))
			if err != nil {
				return nil, err
			}
			and = append(and, r)
		}
		cond = append(cond, and)
	}
	return cond, nil
}

func parseRel(s string) (cldrRel, error) {
	var r cldrRel
	f := strings.Fields(s)
	if len(f) < 3 || len(f[0]) != 1 || !strings.Contains("niwvftec", f[0]) {
		return r, fmt.Errorf("relation %q", s)
	}
	r.operand = f[0][0]
	f = f[1:]
	if f[0] == "%" {
		if len(f) < 4 {
			return r, fmt.Errorf("relation %q", s)
		}
		m, err := strconv.Atoi(f[1])
		if err != nil || m <= 0 {
			return r, fmt.Errorf("relation %q", s)
		}
		r.mod = m
		f = f[2:]
	}
	switch f[0] {
	case "=":
	case "!=":
		r.negate = true
	default:
		return r, fmt.Errorf("relation %q", s)
	}
	for _, item := range strings.Split(strings.Join(f[1:], ""), ",") {
		lo, hi, isRange := strings.Cut(item, "..")
		a, err := strconv.Atoi(lo)
		if err != nil {
			return r, fmt.Errorf("relation %q", s)
		}
		b := a
		if isRange {
			if b, err = strconv.Atoi(hi); err != nil || b < a {
				return r, fmt.Errorf("relation %q", s)
			}
		}
		r.ranges = append(r.ranges, [2]int{a, b})
	}
	return r, nil
}

// ParsePluralForms reads a Plural-Forms header value, such as
// "nplurals=2; plural=(n != 1);". The expression may use n, numbers,
// parentheses, ?:, ||, &&, ==, !=, <, <=, >, >=, +, -, *, / and %.
func ParsePluralForms(s string) (PluralRule, error) {
	var r PluralRule
	var nplurals, expr string
	for _, part := range strings.Split(s, ";") {
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(name) {
		case "nplurals":
			nplurals = strings.TrimSpace(value)
		case "plural":
			expr = strings.TrimSpace(value)
		}
	}
	n, err := strconv.Atoi(nplurals)
	if err != nil || n < 1 || n > 16 {
		return r, fmt.Errorf("i18n: bad nplurals in %q", s)
	}
	p := &cparser{src: expr}
	node, err := p.parse()
	if err != nil {
		return r, fmt.Errorf("i18n: plural expression %q: %v", expr, err)
	}
	r.Forms, r.expr = n, expr
	r.pick = func(n int) int { return node.eval(n) }
	return r, nil
}

// A small C expression evaluator for Plural-Forms.
type cnode struct {
	op      string
	val     int
	a, b, c *cnode
}

func (e *cnode) eval(n int) int {
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	switch e.op {
	case "n":
		return n
	case "num":
		return e.val
	case "?":
		if e.a.eval(n) != 0 {
			return e.b.eval(n)
		}
		return e.c.eval(n)
	case "!":
		return b2i(e.a.eval(n) == 0)
	case "||":
		return b2i(e.a.eval(n) != 0 || e.b.eval(n) != 0)
	case "&&":
		return b2i(e.a.eval(n) != 0 && e.b.eval(n) != 0)
	}
	x, y := e.a.eval(n), e.b.eval(n)
	switch e.op {
	case "==":
		return b2i(x == y)
	case "!=":
		return b2i(x != y)
	case "<":
		return b2i(x < y)
	case "<=":
		return b2i(x <= y)
	case ">":
		return b2i(x > y)
	case ">=":
		return b2i(x >= y)
	case "+":
		return x + y
	case "-":
		return x - y
	case "*":
		return x * y
	case "/":
		if y == 0 {
			return 0
		}
		return x / y
	case "%":
		if y == 0 {
			return 0
		}
		return x % y
	}
	return 0
}

type cparser struct {
	src   string
	pos   int
	depth int
}

func (p *cparser) parse() (*cnode, error) {
	e, err := p.ternary()
	if err != nil {
		return nil, err
	}
	p.space()
	if p.pos != len(p.src) {
		return nil, fmt.Errorf("unexpected %q", p.src[p.pos:])
	}
	return e, nil
}

func (p *cparser) space() {
	for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
		p.pos++
	}
}

func (p *cparser) accept(op string) bool {
	p.space()
	if strings.HasPrefix(p.src[p.pos:], op) {
		// Don't read "<" from "<=", or "!" from "!=".
		rest := p.src[p.pos+len(op):]
		if (op == "<" || op == ">" || op == "!") && strings.HasPrefix(rest, "=") {
			return false
		}
		p.pos += len(op)
		return true
	}
	return false
}

func (p *cparser) ternary() (*cnode, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 100 {
		return nil, fmt.Errorf("too deep")
	}
	cond, err := p.binary(0)
	if err != nil {
		return nil, err
	}
	if !p.accept("?") {
		return cond, nil
	}
	a, err := p.ternary()
	if err != nil {
		return nil, err
	}
	if !p.accept(":") {
		return nil, fmt.Errorf("missing : at %d", p.pos)
	}
	b, err := p.ternary()
	if err != nil {
		return nil, err
	}
	return &cnode{op: "?", a: cond, b: a, c: b}, nil
}

var levels = [][]string{
	{"||"}, {"&&"}, {"==", "!="}, {"<=", ">=", "<", ">"}, {"+", "-"}, {"*", "/", "%"},
}

func (p *cparser) binary(level int) (*cnode, error) {
	if level == len(levels) {
		return p.unary()
	}
	left, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		matched := ""
		for _, op := range levels[level] {
			if p.accept(op) {
				matched = op
				break
			}
		}
		if matched == "" {
			return left, nil
		}
		right, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		left = &cnode{op: matched, a: left, b: right}
	}
}

func (p *cparser) unary() (*cnode, error) {
	p.space()
	if p.accept("!") {
		p.depth++
		defer func() { p.depth-- }()
		if p.depth > 100 {
			return nil, fmt.Errorf("too deep")
		}
		a, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &cnode{op: "!", a: a}, nil
	}
	if p.accept("(") {
		e, err := p.ternary()
		if err != nil {
			return nil, err
		}
		if !p.accept(")") {
			return nil, fmt.Errorf("missing ) at %d", p.pos)
		}
		return e, nil
	}
	p.space()
	if p.pos < len(p.src) && p.src[p.pos] == 'n' {
		p.pos++
		return &cnode{op: "n"}, nil
	}
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
	}
	if start == p.pos {
		if p.pos >= len(p.src) {
			return nil, fmt.Errorf("unexpected end")
		}
		return nil, fmt.Errorf("unexpected %q", p.src[p.pos:])
	}
	v, err := strconv.Atoi(p.src[start:p.pos])
	if err != nil {
		return nil, err
	}
	return &cnode{op: "num", val: v}, nil
}
