package site

import (
	"html"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A small syntax highlighter. It recognises comments, strings, numbers, keywords and calls, which is
// enough for the code in the posts, and leaves everything it does not know as plain text.
//
// Classes (colours are in assets/site.css): hl-c comment, hl-s string, hl-n number or constant,
// hl-k keyword, hl-f function or command, hl-t HTML tag or YAML key.

type language struct {
	line     []string // line comment markers
	block    [2]string
	quotes   []string // longest first
	multi    string   // quote characters whose strings may span lines
	raw      string   // quote characters without backslash escapes
	keywords map[string]bool
	consts   map[string]bool
	calls    bool   // name( is a call
	anyCase  bool   // keywords ignore case
	cpp      bool   // #include and friends
	regex    bool   // /regex/ literals
	shell    bool   // first word is a command, -x is an option
	keys     bool   // "key": is a key (JSON)
	ops      string // operator characters, coloured like keywords
}

const operators = "=+-*/%<>!&|?^~"

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	langC = &language{line: []string{"//"}, block: [2]string{"/*", "*/"}, quotes: []string{`"`, `'`}, calls: true, cpp: true, ops: operators,
		keywords: words(`auto break case char const continue default do double else enum extern float for goto if inline
			int long register restrict return short signed sizeof static struct switch typedef union unsigned void
			volatile while bool size_t ssize_t uint8_t uint16_t uint32_t uint64_t int8_t int16_t int32_t int64_t FILE`),
		consts: words("NULL EOF true false stdin stdout stderr")}
	langJS = &language{line: []string{"//"}, block: [2]string{"/*", "*/"}, quotes: []string{`"`, `'`, "`"}, multi: "`",
		calls: true, regex: true, ops: operators,
		keywords: words(`async await break case catch class const continue debugger default delete do else export extends
			finally for from function if import in instanceof interface let new of return static switch throw try type
			typeof var void while yield as enum implements private public readonly`),
		consts: words("true false null undefined NaN Infinity this super arguments")}
	langPython = &language{line: []string{"#"}, quotes: []string{`"""`, `'''`, `"`, `'`}, calls: true, ops: operators,
		keywords: words(`and as assert async await break class continue def del elif else except finally for from global
			if import in is lambda nonlocal not or pass raise return try while with yield`),
		consts: words("True False None self")}
	langShell = &language{line: []string{"#"}, quotes: []string{`"`, `'`}, multi: `"'`, raw: `'`, shell: true,
		keywords: words("if then else elif fi for while until do done case esac in function return export local set")}
	langPowerShell = &language{line: []string{"#"}, block: [2]string{"<#", "#>"}, quotes: []string{`"`, `'`}, raw: `"'`,
		shell: true, anyCase: true, keywords: words("if else elseif foreach for while function return param try catch")}
	langSQL = &language{line: []string{"--"}, block: [2]string{"/*", "*/"}, quotes: []string{`"`, `'`, "`"}, calls: true, anyCase: true, ops: operators,
		keywords: words(`select from where and or not in is as on join left right inner outer full cross group by order
			having limit offset union all distinct case when then else end with insert into values update set delete
			create table view over partition between like unnest asc desc interval`),
		consts: words("true false null")}

	languages = map[string]*language{
		"c": langC, "h": langC, "cpp": langC,
		"js": langJS, "javascript": langJS, "ts": langJS, "typescript": langJS, "jsx": langJS, "tsx": langJS,
		"python": langPython, "py": langPython, "sql": langSQL,
		"bash": langShell, "sh": langShell, "shell": langShell,
		"powershell": langPowerShell,
		"cmd":        {line: []string{"REM ", "::"}, quotes: []string{`"`}, raw: `"`, shell: true},
		"asm":        {line: []string{";", "#"}, quotes: []string{`"`}},
		"json":       {line: []string{"//"}, quotes: []string{`"`}, keys: true, consts: words("true false null")},
	}
)

// Highlight returns code as escaped HTML with <span class="hl-…"> around the tokens it knows.
func Highlight(lang, code string) string {
	h := &highlighter{}
	switch lang = strings.ToLower(lang); lang {
	case "html", "xml":
		h.html(code)
	case "yaml", "yml":
		h.yaml(code)
	default:
		if l := languages[lang]; l != nil {
			h.code(l, code)
		} else {
			h.text(code)
		}
	}
	return h.out.String()
}

type highlighter struct{ out strings.Builder }

// The code is ours, so escaping is the whole job: every byte goes through here exactly once.
func (h *highlighter) text(s string) { h.out.WriteString(html.EscapeString(s)) }

func (h *highlighter) token(class, s string) {
	if s == "" {
		return
	}
	h.out.WriteString(`<span class="hl-` + class + `">`)
	h.text(s)
	h.out.WriteString(`</span>`)
}

func (h *highlighter) code(l *language, s string) {
	i := 0
	command := l.shell // the next word is a command
	last := byte('\n') // last character that is not a space
	take := func(class string, n int) {
		if class == "" {
			h.text(s[i : i+n])
		} else {
			h.token(class, s[i:i+n])
		}
		if t := strings.TrimRight(s[i:i+n], " \t"); t != "" {
			last = t[len(t)-1]
		}
		i += n
	}
	for i < len(s) {
		rest := s[i:]
		c := s[i]
		startsWord := i == 0 || s[i-1] == ' ' || s[i-1] == '\t' || s[i-1] == '\n'

		if n := l.comment(rest, startsWord, last); n > 0 {
			take("c", n)
			continue
		}
		if l.cpp && c == '#' && last == '\n' {
			n := 1 + prefixLen(rest[1:], isLetter)
			include := rest[:n] == "#include"
			take("k", n)
			if j := strings.IndexAny(s[i:], "<\"\n"); include && j >= 0 && s[i+j] == '<' {
				if k := strings.IndexAny(s[i+j:], ">\n"); k > 0 && s[i+j+k] == '>' {
					take("", j)
					take("s", k+1)
				}
			}
			continue
		}
		if n := l.str(rest); n > 0 {
			class := "s"
			if l.keys && strings.HasPrefix(strings.TrimLeft(rest[n:], " \t"), ":") {
				class = "n"
			}
			take(class, n)
			command = false
			continue
		}
		if l.regex && c == '/' && strings.IndexByte("(,=:[!&|?{};\n", last) >= 0 {
			if n := regexLen(rest); n > 0 {
				take("s", n)
				continue
			}
		}
		if l.shell {
			switch {
			case c == '\n' && last != '\\', c == ';', c == '(':
				command = true
				take("", 1)
				if c == '\n' {
					last = '\n'
				}
				continue
			case c == '|', c == '&':
				command = true
				take("k", prefixLen(rest, func(r rune) bool { return r == '|' || r == '&' }))
				continue
			case c == '<', c == '>':
				take("k", prefixLen(rest, func(r rune) bool { return r == '<' || r == '>' }))
				continue
			case c == '-' && startsWord:
				take("n", 1+prefixLen(rest[1:], func(r rune) bool { return isWord(r) || r == '-' }))
				continue
			case shellWord(c):
				// A whole word at once: in paths and URLs, parts that look like keywords or numbers are not.
				n := prefixLen(rest, func(r rune) bool { return r >= utf8.RuneSelf || shellWord(byte(r)) })
				word := rest[:n]
				switch {
				case startsWord && l.keyword(word):
					take("k", n)
				case command && strings.Contains(word, "="):
					take("", n) // VAR=value before the command
				case command && word != "$" && word != "\\":
					take("f", n)
					command = false
				case word == "$" || word == "\\":
					take("", n)
				case prefixLen(word, isDigit) == n:
					take("n", n)
				default:
					take("s", n)
				}
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(rest)
		switch {
		case !l.shell && (isDigit(r) || c == '-' && l.keys && len(rest) > 1 && isDigit(rune(rest[1]))):
			take("n", numberLen(rest))
		case !l.shell && isWord(r):
			n := prefixLen(rest, isWord)
			word := rest[:n]
			switch {
			case l.keyword(word):
				take("k", n)
			case l.consts[word] || l.anyCase && l.consts[strings.ToLower(word)]:
				take("n", n)
			case l.calls && strings.HasPrefix(rest[n:], "("):
				take("f", n)
			default:
				take("", n)
			}
		case strings.IndexByte(l.ops, c) >= 0:
			// Stop before a comment: a = b /* c */.
			n := 1
			for n < len(rest) && strings.IndexByte(l.ops, rest[n]) >= 0 && l.comment(rest[n:], false, last) == 0 {
				n++
			}
			take("k", n)
		default:
			take("", size)
			if c == '\n' {
				last = '\n'
			}
		}
	}
}

func (l *language) keyword(w string) bool {
	return l.keywords[w] || l.anyCase && l.keywords[strings.ToLower(w)]
}

// comment returns the length of the comment at the start of s, or 0.
func (l *language) comment(s string, startsWord bool, last byte) int {
	if open := l.block[0]; open != "" && strings.HasPrefix(s, open) {
		if j := strings.Index(s[len(open):], l.block[1]); j >= 0 {
			return len(open) + j + len(l.block[1])
		}
		return len(s)
	}
	for _, m := range l.line {
		// In a shell, # inside a word is not a comment: file#1.
		if strings.HasPrefix(s, m) && (!l.shell || startsWord) {
			return lineLen(s)
		}
	}
	return 0
}

// str returns the length of the string literal at the start of s, or 0 if it is never closed:
// an apostrophe in program output must not colour the rest of the block.
func (l *language) str(s string) int {
	for _, q := range l.quotes {
		if !strings.HasPrefix(s, q) {
			continue
		}
		multi := len(q) == 3 || strings.Contains(l.multi, q)
		escapes := !strings.Contains(l.raw, q)
		for i := len(q); i < len(s); i++ {
			switch {
			case escapes && s[i] == '\\':
				i++
			case strings.HasPrefix(s[i:], q):
				return i + len(q)
			case s[i] == '\n' && !multi:
				return 0
			}
		}
		return 0
	}
	return 0
}

func shellWord(c byte) bool {
	return c >= utf8.RuneSelf || strings.IndexByte(" \t\n\r|;&()<>\"'`", c) < 0
}

func regexLen(s string) int {
	class := false
	for i := 1; i < len(s) && s[i] != '\n'; i++ {
		switch {
		case s[i] == '\\':
			i++
		case s[i] == '[':
			class = true
		case s[i] == ']':
			class = false
		case s[i] == '/' && !class:
			return i + 1 + prefixLen(s[i+1:], isLetter)
		}
	}
	return 0
}

func numberLen(s string) int {
	n := 1 + prefixLen(s[1:], func(r rune) bool { return isWord(r) || r == '.' })
	if e := s[n-1]; (e == 'e' || e == 'E') && n+1 < len(s) && (s[n] == '-' || s[n] == '+') && !strings.HasPrefix(s, "0x") {
		n += 1 + prefixLen(s[n+1:], isDigit)
	}
	return n
}

var yamlConst = regexp.MustCompile(`^(true|false|null|-?[0-9]+(\.[0-9]+)?)$`)

func (h *highlighter) yaml(s string) {
	l := &language{quotes: []string{`"`, `'`}, raw: `'`}
	for line := range strings.Lines(s) {
		body := strings.TrimLeft(line, " -")
		h.text(line[:len(line)-len(body)])
		// A key ends at the first ": " or at a colon that ends the line.
		if i := strings.Index(body, ":"); i > 0 && !strings.ContainsAny(body[:i], " #\"'") &&
			(i+1 == len(body) || body[i+1] == ' ' || body[i+1] == '\n') {
			h.token("t", body[:i])
			value := strings.TrimLeft(body[i+1:], " ")
			h.text(body[i : len(body)-len(value)])
			body = value
		}
		for body != "" {
			if n := l.str(body); n > 0 {
				h.token("s", body[:n])
				body = body[n:]
			} else if body[0] == '#' {
				n := lineLen(body)
				h.token("c", body[:n])
				h.text(body[n:])
				break
			} else {
				// A plain value, up to the next quote or " #" comment.
				n := 1
				for n < len(body) && body[n] != '"' && body[n] != '\'' && !(body[n] == '#' && body[n-1] == ' ') {
					n++
				}
				value := strings.TrimSpace(body[:n])
				class := "s"
				if yamlConst.MatchString(value) {
					class = "n"
				}
				start := strings.Index(body[:n], value)
				h.text(body[:start])
				h.token(class, value)
				h.text(body[start+len(value) : n])
				body = body[n:]
			}
		}
	}
}

func (h *highlighter) html(s string) {
	for s != "" {
		if strings.HasPrefix(s, "<!--") {
			n := len(s)
			if j := strings.Index(s, "-->"); j >= 0 {
				n = j + 3
			}
			h.token("c", s[:n])
			s = s[n:]
			continue
		}
		name := 0
		if s[0] == '<' {
			name = 1
			if strings.HasPrefix(s, "</") {
				name = 2
			}
			if n := prefixLen(s[name:], func(r rune) bool { return isWord(r) || r == '-' || r == '!' }); n > 0 {
				tag := s[name : name+n]
				h.text(s[:name])
				h.token("t", tag)
				s = h.attributes(s[name+n:])
				if name == 1 && strings.EqualFold(tag, "script") {
					n := strings.Index(strings.ToLower(s), "</script")
					if n < 0 || len(strings.ToLower(s)) != len(s) {
						n = len(s)
					}
					h.code(langJS, s[:n])
					s = s[n:]
				}
				continue
			}
		}
		n := strings.IndexByte(s[1:], '<') + 1
		if n == 0 {
			n = len(s)
		}
		h.text(s[:n])
		s = s[n:]
	}
}

// attributes writes the inside of a tag up to and including ">" and returns what follows.
func (h *highlighter) attributes(s string) string {
	l := &language{quotes: []string{`"`, `'`}, multi: `"'`, raw: `"'`}
	for s != "" {
		if n := l.str(s); n > 0 {
			h.token("s", s[:n])
			s = s[n:]
			continue
		}
		if n := prefixLen(s, func(r rune) bool { return isWord(r) || r == '-' || r == ':' }); n > 0 {
			h.token("f", s[:n])
			s = s[n:]
			continue
		}
		_, n := utf8.DecodeRuneInString(s)
		end := s[0] == '>'
		h.text(s[:n])
		if s = s[n:]; end {
			break
		}
	}
	return s
}

func lineLen(s string) int {
	if n := strings.IndexByte(s, '\n'); n >= 0 {
		return n
	}
	return len(s)
}

func prefixLen(s string, ok func(rune) bool) int {
	if n := strings.IndexFunc(s, func(r rune) bool { return !ok(r) }); n >= 0 {
		return n
	}
	return len(s)
}

func isDigit(r rune) bool  { return r >= '0' && r <= '9' }
func isLetter(r rune) bool { return unicode.IsLetter(r) }
func isWord(r rune) bool   { return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) }
