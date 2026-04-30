package cli

import (
	"reflect"
	"testing"

	tclib "github.com/katbyte/tctest/lib/tc"
)

func TestTestResultLinesNormalizesTeamCityEscapedNewlines(t *testing.T) {
	body := "[00:00:01] : [TestA] ##teamcity[testStdOut name='TestA' out='=== RUN   TestA|n--- FAIL: TestA (1.23s)|nFAIL|n']\n" +
		"--- PASS: TestB (2.34s)\n" +
		"--- PASS: TestB (2.34s)\n"

	expected := []string{
		"--- FAIL: TestA (1.23s)",
		"--- PASS: TestB (2.34s)",
	}

	if actual := testResultLines(body); !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected test result lines:\nactual:   %#v\nexpected: %#v", actual, expected)
	}
}

func TestTestOccurrenceLinesOrdersFailuresFirst(t *testing.T) {
	testOccurrences := []tclib.TestOccurrence{
		{Name: "TestPass", Status: "SUCCESS", Duration: "2345"},
		{Name: "TestFail", Status: "FAILURE", Duration: "1234"},
		{Name: "TestSkip", Status: "UNKNOWN", Duration: "3456"},
	}

	expected := []string{
		"--- FAIL: TestFail (1.23s)",
		"--- PASS: TestPass (2.35s)",
		"--- SKIP: TestSkip (3.46s)",
	}

	if actual := testOccurrenceLines(testOccurrences); !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected test occurrence lines:\nactual:   %#v\nexpected: %#v", actual, expected)
	}
}
