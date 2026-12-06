package domain

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Result struct {
	Status    string
	Operation string
	CardLast4 string
	Reason    string
}

// Valid reports whether the result's public fields satisfy the v1 contract.
func (r Result) Valid() bool {
	switch r.Status {
	case "parsed":
		return (r.Operation == "block" || r.Operation == "unblock") &&
			len(r.CardLast4) == 4 && asciiDigits.MatchString(r.CardLast4)
	case "manual_review":
		switch r.Reason {
		case "conflicting_operations", "negated_operation", "unknown_operation", "ambiguous_card", "missing_card":
			return true
		}
	}
	return false
}

type Rules struct{}

var (
	words      = regexp.MustCompile(`[\pL\pN]+`)
	operations = map[string]string{
		"блокировать": "block", "блокируй": "block", "блокируйте": "block",
		"заблокировать": "block", "заблокируй": "block", "заблокируйте": "block",
		"разблокировать": "unblock", "разблокируй": "unblock", "разблокируйте": "unblock",
	}
	cardContext = regexp.MustCompile(`(?:карт(?:а|у|ы|е|ой|ою)?|card)[\s\p{Zs}:№#-]*(?:(?:номер|заканчивается[\s\p{Zs}]+на|оканчивается[\s\p{Zs}]+на)[\s\p{Zs}:№#-]*)?`)
	cardNumber  = regexp.MustCompile(`^(?:([*•xх]{2,12})[\s\p{Zs}-]*)?([\p{Nd}]+(?:(?:[\s\p{Zs}\p{Pd}]+|[./])[\p{Nd}]+)*)`)
	cardListGap = regexp.MustCompile(`^(?:[\t\p{Zs}]+(?:и|или)[\t\p{Zs}]+|[\t\p{Zs}]*,[\t\p{Zs}]*(?:(?:и|или)[\t\p{Zs}]+)?)`)
	asciiDigits = regexp.MustCompile(`^[0-9]+$`)
	wordGap     = regexp.MustCompile(`^[\t\p{Zs}]*$`)
)

func (Rules) Extract(text string) Result {
	text = strings.ToLower(text)
	operation, reason := extractOperation(text)
	if reason != "" {
		return manual(reason)
	}

	candidates := cardReferences(text)
	if len(candidates) > 1 {
		return manual("ambiguous_card")
	}
	for key, supported := range candidates {
		if supported {
			number := key.number
			return Result{Status: "parsed", Operation: operation, CardLast4: number[len(number)-4:]}
		}
	}
	return manual("missing_card")
}

func extractOperation(text string) (string, string) {
	var found string
	negated := false
	matches := words.FindAllStringIndex(text, -1)
	for i, word := range matches {
		if operation, ok := operations[text[word[0]:word[1]]]; ok {
			if found != "" && found != operation {
				return "", "conflicting_operations"
			}
			found = operation
			negated = negated || operationNegated(text, matches, i)
		}
	}
	if negated {
		return "", "negated_operation"
	}
	if found == "" {
		return "", "unknown_operation"
	}
	return found, ""
}

func operationNegated(text string, matches [][]int, operationIndex int) bool {
	modal := false
	for i := operationIndex - 1; i >= 0; i-- {
		start, end := matches[i][0], matches[i][1]
		if !wordGap.MatchString(text[end:matches[i+1][0]]) {
			break
		}
		switch word := text[start:end]; word {
		case "не", "нельзя", "никогда", "нежелательно":
			return true
		case "надо", "нужно", "стоит", "следует", "прошу", "хочу", "желательно":
			if modal {
				return false
			}
			modal = true
		case "сейчас", "пока", "сегодня", "уже", "снова", "больше", "ещё", "еще", "срочно", "немедленно", "пожалуйста", "очень":
		default:
			return false
		}
	}
	return false
}

type cardKey struct {
	number       string
	unrecognized bool
}

type cardReference struct {
	key       cardKey
	supported bool
}

func cardReferences(text string) map[cardKey]bool {
	references := make(map[cardKey]bool)
	for _, context := range cardContext.FindAllStringIndex(text, -1) {
		if endsInWord(text[:context[0]]) {
			continue
		}
		tail := text[context[1]:]
		reference, width := readCard(tail)
		if width == 0 {
			continue
		}
		references[reference.key] = references[reference.key] || reference.supported
		for tail = tail[width:]; ; tail = tail[width:] {
			gap := cardListGap.FindStringIndex(tail)
			if gap == nil {
				break
			}
			tail = tail[gap[1]:]
			reference, width = readCard(tail)
			if width == 0 || !reference.listItem() {
				break
			}
			references[reference.key] = references[reference.key] || reference.supported
		}
	}
	return references
}

func readCard(text string) (cardReference, int) {
	match := cardNumber.FindStringSubmatchIndex(text)
	if match == nil {
		return cardReference{}, 0
	}
	number := text[match[4]:match[5]]
	masked := match[2] >= 0
	supportedLength := len(number) == 4 || (len(number) == 16 && !masked)
	complete := !continuesCardNumber(text[match[1]:])
	supported := supportedLength && asciiDigits.MatchString(number) && complete
	key := cardKey{number: number, unrecognized: !supported}
	// Compare full numbers by their digits while keeping the original support decision.
	if complete && !masked && len(number) > 16 {
		digits := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) || unicode.Is(unicode.Pd, r) {
				return -1
			}
			return r
		}, number)
		if len(digits) == 16 && asciiDigits.MatchString(digits) {
			key = cardKey{number: digits}
		}
	}
	return cardReference{key: key, supported: supported}, match[1]
}

func (r cardReference) listItem() bool {
	if r.supported {
		return true
	}
	// An unlabelled number counts as a second reference only if it looks like a card number.
	digits := 0
	for _, c := range r.key.number {
		if unicode.IsDigit(c) {
			digits++
		}
	}
	return digits == 16
}

func endsInWord(prefix string) bool {
	r, _ := utf8.DecodeLastRuneInString(prefix)
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_'
}

func continuesCardNumber(suffix string) bool {
	first, _ := utf8.DecodeRuneInString(suffix)
	if unicode.IsLetter(first) || first == '_' {
		return true
	}
	for _, r := range suffix {
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		return unicode.IsNumber(r)
	}
	return false
}

func manual(reason string) Result {
	return Result{Status: "manual_review", Reason: reason}
}
