package textdiff

import (
	"regexp"
	"strings"
)

// Secret and control blocks: the lines of a listing that differ between
// two captures without the configuration having changed in any way a
// person cares about — a certificate issued anew, values a device
// encrypts anew for every listing, UUIDs the device assigns, the control
// envelope of a small-business switch's listing. secretMask marks them so
// the comparison leaves them out and the window shows them dimmed, and
// counts them: what is left out is always said.
//
// The decision is a state machine over the raw lines (trailing blanks
// removed), one rule per line in this order:
//
//  1. inside an ENC value: every line until a FortiGate keyword line
//  2. inside a quoted key: every line until one ending in a quote
//  3. "set <key-ish> "…" opens a quoted key (multi-line unless closed)
//  4. inside a PEM block: every line until -----END or a closing quote
//  5. a line with -----BEGIN opens a PEM block
//  6. inside a Cisco PKI certificate: every line until a bare "quit"
//  7. "certificate <word>" followed by a hex chunk opens one
//  8. set uuid / set snmp-index / set <word> ENC (opens 1)
//  9. "ENC" followed by a base64-looking run
// 10. ssd-control-start / -end: the envelope only (always)
// 11. unit-type-control-start … -end: the whole block (always)
// 12. a line that names a uuid and carries one
//
// A block of 2, 4 or 6 that is not closed is no block: where a line comes
// that cannot stand inside it (a command inside a quoted key, a line with
// blanks inside a PEM block, a line that is not hex inside a certificate),
// or where the text ends, the lines since its opening are gone over again
// as if it had not been opened. Otherwise one "-----BEGIN" in a banner
// would hide every line after it, and two texts that differ would count as
// the same.

var (
	fgKeyword   = regexp.MustCompile(`(?i)^\s*(set|unset|next|end|config|edit|append|delete|move|purge|rename|clone)\b`)
	quotedKey   = regexp.MustCompile(`(?i)^\s*set\s+(public-key|private-key|ssh-public-key|ssh-key|image-base64|certificate|ca|cert)\s+"`)
	pkiOpen     = regexp.MustCompile(`(?i)^\s*certificate\s+\S`)
	hexChunk    = regexp.MustCompile(`^\s*[0-9A-Fa-f]{8}(\s+[0-9A-Fa-f]{8})*\s*$`)
	bareQuit    = regexp.MustCompile(`(?i)^\s*quit\s*$`)
	fgOneLine   = regexp.MustCompile(`(?i)^\s*set\s+(uuid|snmp-index)\s`)
	fgEnc       = regexp.MustCompile(`(?i)^\s*set\s+\S+\s+ENC\s`)
	encValue    = regexp.MustCompile(`\bENC\b\s*[A-Za-z0-9+/=]{20,}`)
	uuidWord    = regexp.MustCompile(`(?i)\buuid\b`)
	uuidValue   = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	ssdControl  = regexp.MustCompile(`(?i)^\s*ssd-control-(start|end)\b`)
	unitTypeCtl = regexp.MustCompile(`(?i)^\s*unit-type-control-(start|end)\b`)
	// What cannot stand inside an open block.
	hexLine   = regexp.MustCompile(`^[0-9A-Fa-f]+(\s+[0-9A-Fa-f]+)*$`)
	fgCommand = regexp.MustCompile(`(?i)^\s*(set|unset|next|end|config|edit)(\s|$)`)
	pemLine   = regexp.MustCompile(`^\s*([A-Za-z0-9+/=]+|[A-Za-z][A-Za-z0-9-]*: \S.*)?\s*$`)
)

type secretState int

const (
	secNone secretState = iota
	secEnc
	secQuoted
	secPEM
	secPKI
	secUnitType
)

// secretMask returns, for each line, whether it is part of a secret or
// control block. With secrets false only the control envelopes (rules 10
// and 11) are marked: they are not configuration whatever the option.
func secretMask(lines []string, secrets bool) []bool {
	mask := make([]bool, len(lines))
	// plain marks the lines that looked like the opening of a block that
	// was never closed: they open nothing when they are gone over again.
	plain := make([]bool, len(lines))
	st := secNone
	open := 0 // the line that opened the block of st
	for i := 0; i <= len(lines); i++ {
		unclosed := st == secQuoted || st == secPEM || st == secPKI
		if i == len(lines) {
			if !unclosed {
				break
			}
		} else if l := strings.TrimRight(lines[i], " \t\r"); !unclosed ||
			!((st == secQuoted && fgCommand.MatchString(l) && !strings.HasSuffix(l, `"`)) ||
				(st == secPEM && !pemLine.MatchString(l) && !strings.Contains(l, "-----END") && !strings.HasSuffix(l, `"`)) ||
				(st == secPKI && !bareQuit.MatchString(l) && strings.TrimSpace(l) != "" && !hexLine.MatchString(strings.TrimSpace(l)))) {
			st, open = secretLine(lines, i, l, st, open, secrets, mask, plain[i])
			continue
		}
		// The block is not closed: back to its opening.
		for k := open; k < i && k < len(lines); k++ {
			mask[k] = false
		}
		plain[open] = true
		st, i = secNone, open-1
	}
	return mask
}

// secretLine does one line of secretMask: it marks the line if it belongs
// to a block or is one of the single lines, and gives the state after it.
// With plain, the line opens no block.
func secretLine(lines []string, i int, l string, st secretState, open int, secrets bool, mask []bool, plain bool) (secretState, int) {
	switch st {
	case secUnitType:
		mask[i] = true
		if m := unitTypeCtl.FindStringSubmatch(l); m != nil && strings.EqualFold(m[1], "end") {
			st = secNone
		}
		return st, open
	case secEnc:
		if strings.TrimSpace(l) != "" && !fgKeyword.MatchString(l) {
			mask[i] = true
			return st, open
		}
		st = secNone
	case secQuoted:
		mask[i] = true
		if strings.HasSuffix(l, `"`) {
			st = secNone
		}
		return st, open
	case secPEM:
		mask[i] = true
		if strings.Contains(l, "-----END") || strings.HasSuffix(l, `"`) {
			st = secNone
		}
		return st, open
	case secPKI:
		mask[i] = true
		if bareQuit.MatchString(l) {
			st = secNone
		}
		return st, open
	}
	// Control envelopes, whatever the option.
	if ssdControl.MatchString(l) {
		mask[i] = true
		return st, open
	}
	if m := unitTypeCtl.FindStringSubmatch(l); m != nil {
		mask[i] = true
		if strings.EqualFold(m[1], "start") {
			st = secUnitType
		}
		return st, open
	}
	if !secrets {
		return st, open
	}
	switch {
	case !plain && quotedKey.MatchString(l):
		mask[i] = true
		if !closedQuote(l) {
			st, open = secQuoted, i
		}
	case !plain && strings.Contains(l, "-----BEGIN "):
		mask[i] = true
		if !strings.Contains(l, "-----END") {
			st, open = secPEM, i
		}
	case !plain && pkiOpen.MatchString(l) && nextIsHex(lines, i+1):
		mask[i] = true
		st, open = secPKI, i
	case fgEnc.MatchString(l):
		mask[i] = true
		st = secEnc
	case fgOneLine.MatchString(l), encValue.MatchString(l):
		mask[i] = true
	case uuidWord.MatchString(l) && uuidValue.MatchString(l):
		mask[i] = true
	}
	return st, open
}

// closedQuote says whether the quoted value opened on this line is also
// closed on it: a second quote after the opening one.
func closedQuote(l string) bool {
	i := strings.Index(l, `"`)
	return i >= 0 && strings.Contains(l[i+1:], `"`)
}

// nextIsHex: the next non-blank line is a run of hex words (the body of a
// Cisco PKI certificate), so "certificate <word>" opens one and is not an
// ordinary setting that happens to start with the word.
func nextIsHex(lines []string, i int) bool {
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		return hexChunk.MatchString(lines[i])
	}
	return false
}
