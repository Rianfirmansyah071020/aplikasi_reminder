package service

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type MessageSafetyPolicy struct {
	SafeMode             bool
	MaxChars             int
	MaxLinks             int
	MaxRepeatedChar      int
	AppendOptOutNote     bool
	OptOutText           string
	CollapseWhitespace   bool
	SoftenSpammyLanguage bool
}

func DefaultMessageSafetyPolicy() MessageSafetyPolicy {
	return MessageSafetyPolicy{
		SafeMode:             true,
		MaxChars:             900,
		MaxLinks:             1,
		MaxRepeatedChar:      3,
		AppendOptOutNote:     true,
		OptOutText:           "Jika pesan ini tidak relevan, balas STOP agar kami dapat meninjau kembali daftar penerima.",
		CollapseWhitespace:   true,
		SoftenSpammyLanguage: true,
	}
}

var (
	multiBlankLineRe = regexp.MustCompile(`\n{3,}`)
	spaceLineRe      = regexp.MustCompile(`[ \t]+\n`)
	multiSpaceRe     = regexp.MustCompile(`[ \t]{2,}`)
	urlRe            = regexp.MustCompile(`(?i)\b((https?://|www\.)\S+)`)
)

func NormalizeChatText(message string) string {
	message = strings.ReplaceAll(message, "\r\n", "\n")
	message = strings.ReplaceAll(message, "\r", "\n")
	message = strings.TrimSpace(message)
	message = spaceLineRe.ReplaceAllString(message, "\n")
	message = multiSpaceRe.ReplaceAllString(message, " ")
	message = multiBlankLineRe.ReplaceAllString(message, "\n\n")
	return strings.TrimSpace(message)
}

func LimitRepeatedCharacters(message string, maxRepeat int) string {
	if maxRepeat <= 0 {
		return message
	}

	var builder strings.Builder
	var prev rune
	repeat := 0
	for _, r := range message {
		if r == prev {
			repeat++
		} else {
			prev = r
			repeat = 1
		}
		if repeat <= maxRepeat || unicode.IsSpace(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func SoftLimitAllCaps(message string) string {
	words := strings.Fields(message)
	if len(words) == 0 {
		return message
	}

	changed := false
	for i, word := range words {
		trimmed := strings.Trim(word, ".,;:!?()[]{}\"'")
		if utf8.RuneCountInString(trimmed) < 8 {
			continue
		}
		letters := 0
		upper := 0
		for _, r := range trimmed {
			if unicode.IsLetter(r) {
				letters++
				if unicode.IsUpper(r) {
					upper++
				}
			}
		}
		if letters >= 8 && upper == letters {
			words[i] = strings.ToLower(word)
			changed = true
		}
	}
	if !changed {
		return message
	}
	return strings.Join(words, " ")
}

func LimitLinks(message string, maxLinks int) string {
	if maxLinks <= 0 {
		return urlRe.ReplaceAllString(message, "[tautan dihapus]")
	}

	count := 0
	return urlRe.ReplaceAllStringFunc(message, func(link string) string {
		count++
		if count <= maxLinks {
			return link
		}
		return "[tautan tambahan dihapus]"
	})
}

func LimitRunes(message string, maxChars int) string {
	if maxChars <= 0 || utf8.RuneCountInString(message) <= maxChars {
		return message
	}

	runes := []rune(message)
	if maxChars <= 3 {
		return string(runes[:maxChars])
	}
	cut := maxChars - 3
	for cut > 0 && !unicode.IsSpace(runes[cut-1]) {
		cut--
	}
	if cut < maxChars/2 {
		cut = maxChars - 3
	}
	return strings.TrimSpace(string(runes[:cut])) + "..."
}

func appendOptOutNote(message string, policy MessageSafetyPolicy) string {
	if !policy.AppendOptOutNote {
		return message
	}
	optOut := strings.TrimSpace(policy.OptOutText)
	if optOut == "" {
		optOut = DefaultMessageSafetyPolicy().OptOutText
	}
	lowerMessage := strings.ToLower(message)
	lowerOptOut := strings.ToLower(optOut)
	if strings.Contains(lowerMessage, lowerOptOut) || strings.Contains(lowerMessage, "balas stop") {
		return message
	}
	return strings.TrimSpace(message) + "\n\n" + optOut
}

func PrepareOutboundMessage(message string, channel string, policy MessageSafetyPolicy) string {
	if policy.MaxChars <= 0 {
		policy.MaxChars = DefaultMessageSafetyPolicy().MaxChars
	}
	if policy.MaxLinks < 0 {
		policy.MaxLinks = DefaultMessageSafetyPolicy().MaxLinks
	}
	if policy.MaxRepeatedChar <= 0 {
		policy.MaxRepeatedChar = DefaultMessageSafetyPolicy().MaxRepeatedChar
	}
	if strings.TrimSpace(policy.OptOutText) == "" {
		policy.OptOutText = DefaultMessageSafetyPolicy().OptOutText
	}

	message = NormalizeChatText(message)
	if policy.SafeMode {
		message = LimitRepeatedCharacters(message, policy.MaxRepeatedChar)
		message = LimitLinks(message, policy.MaxLinks)
		if policy.SoftenSpammyLanguage {
			message = SoftLimitAllCaps(message)
		}
	}

	if strings.EqualFold(strings.TrimSpace(channel), "whatsapp") {
		message = appendOptOutNote(message, policy)
	}

	message = NormalizeChatText(message)
	message = LimitRunes(message, policy.MaxChars)
	return NormalizeChatText(message)
}

func PersonalizeMessage(message string, recipient string) string {
	recipient = strings.TrimSpace(recipient)
	message = NormalizeChatText(message)
	if recipient == "" {
		return message
	}

	replacements := []string{
		"Halo Bapak/Ibu,",
		"Halo Bapak/Ibu",
		"Yth. Bapak/Ibu,",
		"Yth. Bapak/Ibu",
		"Kepada Bapak/Ibu,",
		"Kepada Bapak/Ibu",
	}
	for _, old := range replacements {
		if strings.HasPrefix(message, old) {
			punctuation := ","
			if !strings.HasSuffix(old, ",") {
				punctuation = ""
			}
			return strings.Replace(message, old, "Halo "+recipient+punctuation, 1)
		}
	}

	lower := strings.ToLower(message)
	if strings.HasPrefix(lower, "halo ") || strings.HasPrefix(lower, "yth. ") || strings.HasPrefix(lower, "kepada ") {
		return message
	}
	return "Halo " + recipient + ",\n\n" + message
}
