package normalize

import (
	"regexp"
	"strings"
)

var camelSplit = regexp.MustCompile(`([a-z])([A-Z])`)

func TypeName(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return input
	}

	if strings.Contains(input, " ") {
		return titleCase(input)
	}

	compound := map[string]string{
		"userstory":      "User Story",
		"testcase":       "Test Case",
		"testplan":       "Test Plan",
		"testsuite":      "Test Suite",
		"servicerequest": "Service Request",
	}
	key := strings.ToLower(strings.ReplaceAll(input, "-", ""))
	if v, ok := compound[key]; ok {
		return v
	}

	if strings.Contains(input, "-") {
		return titleCase(strings.ReplaceAll(input, "-", " "))
	}

	split := camelSplit.ReplaceAllString(input, "$1 $2")
	if strings.Contains(split, " ") {
		return titleCase(split)
	}

	return titleCase(input)
}

func StateName(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return input
	}

	if strings.Contains(input, " ") {
		return fixAbbr(titleCase(input))
	}

	compound := map[string]string{
		"requiresmoreinfo":        "Requires More Info",
		"requirementsgathering":   "Requirements Gathering",
		"rgbacklog":               "RG Backlog",
		"devapproved":             "Dev Approved",
		"readyfordev":             "Ready for Dev",
		"devtodo":                 "Dev To Do",
		"devinprogress":           "Dev In Progress",
		"codereview":              "Code Review",
		"onhold":                  "On Hold",
		"awsondev":                "AWS (on Dev)",
		"signedoffondev":          "Signed off on Dev",
		"awsonuat":                "AWS (on UAT)",
		"signedoffonuat":          "Signed off on UAT",
		"awsonprod":               "AWS (on Prod)",
		"signedoffonprod":         "Signed off on Prod",
		"awsonclientsite":         "AWS (on Client Site)",
		"inprogress":              "In Progress",
		"businessapproved":        "Business Approved",
		"readyforqa":              "Ready For QA",
		"qainprogress":            "QA In Progress",
		"readytodeploytotestprod": "Ready to Deploy to Test/Prod",
		"readytodeploytouat":      "Ready to Deploy to UAT",
		"qapassed":                "QA Passed",
	}
	key := strings.ToLower(strings.ReplaceAll(input, "-", ""))
	if v, ok := compound[key]; ok {
		return v
	}

	if strings.Contains(input, "-") {
		return fixAbbr(titleCase(strings.ReplaceAll(input, "-", " ")))
	}

	split := camelSplit.ReplaceAllString(input, "$1 $2")
	if strings.Contains(split, " ") {
		return fixAbbr(titleCase(split))
	}

	return fixAbbr(titleCase(input))
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

func fixAbbr(s string) string {
	for _, pair := range [][2]string{
		{"Qa", "QA"}, {"Uat", "UAT"}, {"Aws", "AWS"}, {"Rg", "RG"},
	} {
		wrong, correct := pair[0], pair[1]
		s = strings.ReplaceAll(s, " "+wrong+" ", " "+correct+" ")
		s = strings.ReplaceAll(s, " "+wrong, " "+correct)
		if strings.HasPrefix(s, wrong) {
			s = correct + s[len(wrong):]
		}
	}
	return s
}
