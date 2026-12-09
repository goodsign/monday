package monday

import "strings"

func findInString(where string, what string, foundIndex *int, trimRight *int) (found bool) {
	ind := strings.Index(strings.ToLower(where), strings.ToLower(what))
	if ind != -1 {
		*foundIndex = ind
		*trimRight = len(where) - ind - len(what)
		return true
	}

	return false
}

// commonFormatFunc is used for languages which don't have changed forms of month names dependent
// on their position (after day or standalone)
func commonFormatFunc(value, format string,
	knownDaysShort, knownDaysLong, knownMonthsShort, knownMonthsLong, knownPeriods map[string]string) string {
	l := stringToLayoutItems(value)
	f := stringToLayoutItems(format)
	if len(l) != len(f) {
		return value // layouts does not matches
	}

	sb := &strings.Builder{}
	sb.Grow(32) // Reasonable default size that should fit most strings.

	for i, v := range l {

		var knw map[string]string

		// number of symbols before replaced term
		foundIndex := 0
		trimRight := 0
		lowerCase := false
		upperCase := false
		switch {
		case findInString(f[i].item, "Monday", &foundIndex, &trimRight):
			knw = knownDaysLong
		case findInString(f[i].item, "Mon", &foundIndex, &trimRight):
			knw = knownDaysShort
		case findInString(f[i].item, "January", &foundIndex, &trimRight):
			knw = knownMonthsLong
		case findInString(f[i].item, "Jan", &foundIndex, &trimRight):
			knw = knownMonthsShort
		case findInString(f[i].item, "PM", &foundIndex, &trimRight):
			upperCase = true
			knw = knownPeriods
		case findInString(f[i].item, "pm", &foundIndex, &trimRight):
			lowerCase = true
			knw = knownPeriods
		}

		knw = mapToLowerCase(knw)

		if knw != nil {
			trimmedItem := strings.ToLower(v.item[foundIndex : len(v.item)-trimRight])

			tr, ok := knw[trimmedItem]
			if lowerCase == true {
				tr = strings.ToLower(tr)
			}
			if upperCase {
				tr = strings.ToUpper(tr)
			}

			if ok {
				sb.WriteString(v.item[:foundIndex])
				sb.WriteString(tr)
				sb.WriteString(v.item[len(v.item)-trimRight:])
			} else {
				sb.WriteString(v.item)
			}
		} else {
			sb.WriteString(v.item)
		}
	}
	return sb.String()
}

func hasDigitBefore(l []dateStringLayoutItem, position int) bool {
	if position >= 2 {
		return l[position-2].isDigit && len(l[position-2].item) <= 2
	}
	return false
}

// commonGenitiveFormatFunc is used for languages with genitive forms of names, like Russian.
func commonGenitiveFormatFunc(value, format string,
	knownDaysShort, knownDaysLong, knownMonthsShort, knownMonthsLong,
	knownMonthsGenShort, knownMonthsGenLong, knownPeriods map[string]string) string {

	l := stringToLayoutItems(value)
	f := stringToLayoutItems(format)

	if len(l) != len(f) {
		return value // layouts does not matches
	}

	sb := &strings.Builder{}
	sb.Grow(32) // Reasonable default size that should fit most strings.

	for i, v := range l {
		lowerCase := false
		upperCase := false
		var knw map[string]string
		switch f[i].item {
		case "Mon":
			knw = knownDaysShort
		case "Monday":
			knw = knownDaysLong
		case "Jan":
			if hasDigitBefore(l, i) {
				knw = knownMonthsGenShort
			} else {
				knw = knownMonthsShort
			}
		case "January":
			if hasDigitBefore(l, i) {
				knw = knownMonthsGenLong
			} else {
				knw = knownMonthsLong
			}
		case "PM":
			upperCase = true
			knw = knownPeriods
		case "pm":
			lowerCase = true
			knw = knownPeriods
		}

		knw = mapToLowerCase(knw)

		if knw != nil {
			tr, ok := knw[strings.ToLower(v.item)]
			if !ok {
				sb.WriteString(v.item)
				continue
			}
			if lowerCase == true {
				tr = strings.ToLower(tr)
			}
			if upperCase {
				tr = strings.ToUpper(tr)
			}
			sb.WriteString(tr)
		} else {
			sb.WriteString(v.item)
		}
	}
	return sb.String()
}

func createCommonFormatFunc(locale Locale) internalFormatFunc {
	return func(value, layout string) (res string) {
		return commonFormatFunc(value, layout,
			knownDaysShort[locale], knownDaysLong[locale], knownMonthsShort[locale], knownMonthsLong[locale], knownPeriods[locale])
	}
}

func createCommonFormatFuncWithGenitive(locale Locale) internalFormatFunc {
	return func(value, layout string) (res string) {
		return commonGenitiveFormatFunc(value, layout,
			knownDaysShort[locale], knownDaysLong[locale], knownMonthsShort[locale], knownMonthsLong[locale],
			knownMonthsGenitiveShort[locale], knownMonthsGenitiveLong[locale], knownPeriods[locale])
	}
}

func createCommonParseFunc(locale Locale) internalParseFunc {
	return func(layout, value string) string {
		return commonFormatFunc(value, layout,
			knownDaysShortReverse[locale], knownDaysLongReverse[locale],
			knownMonthsShortReverse[locale], knownMonthsLongReverse[locale], knownPeriodsReverse[locale])
	}
}

func createCommonParseFuncWithGenitive(locale Locale) internalParseFunc {
	return func(layout, value string) (res string) {
		return commonGenitiveFormatFunc(value, layout,
			knownDaysShortReverse[locale], knownDaysLongReverse[locale],
			knownMonthsShortReverse[locale], knownMonthsLongReverse[locale],
			knownMonthsGenitiveShortReverse[locale], knownMonthsGenitiveLongReverse[locale], knownPeriodsReverse[locale])
	}
}

// replaceMonthNumbers replaces month names made of a number and a suffix (like ja_JP "12月")
// with their English names. stringToLayoutItems splits such a name into two items, so
// commonFormatFunc can't match it with 'January' or 'Jan' in the layout.
//
// Names are only replaced when the layout has 'January' or 'Jan'. A layout with a
// numeric month, like "2006年1月2日", has the same "1月" text in it.
func replaceMonthNumbers(layout, value string, longNames, shortNames map[string]string) string {
	var names map[string]string
	var order []string
	switch {
	case strings.Contains(layout, "January"):
		names, order = longNames, monthLongOrder
	case strings.Contains(layout, "Jan"):
		names, order = shortNames, monthShortOrder
	default:
		return value
	}

	// Go from December to January, so "12月" is replaced before "2月" can match inside it.
	for i := len(order) - 1; i >= 0; i-- {
		if name, ok := names[order[i]]; ok {
			value = strings.Replace(value, name, order[i], -1)
		}
	}
	return value
}

func mapToLowerCase(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for k, v := range source {
		result[strings.ToLower(k)] = v
	}
	return result
}
