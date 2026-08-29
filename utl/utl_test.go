package utl

import "fmt"

func ExampleExpandTabs() {
	lines := []string{
		"Eins",
		"  Zwei",
		"\tDrei",
		"\t\tVier",
		" \tFünf",
		"  \tSechs",
		"   \tSieben",
		"    \tAcht",
	}
	for _, line := range lines {
		fmt.Printf("%-15q -> %q\n", line, string(ExpandTabs([]rune(line), 4)))
	}

	// Output:
	// "Eins"          -> "Eins"
	// "  Zwei"        -> "  Zwei"
	// "\tDrei"        -> "    Drei"
	// "\t\tVier"      -> "        Vier"
	// " \tFünf"       -> "    Fünf"
	// "  \tSechs"     -> "    Sechs"
	// "   \tSieben"   -> "    Sieben"
	// "    \tAcht"    -> "        Acht"
}

func ExampleCountColumns() {
	lines := []string{
		"",
		" Eins",
		"\t",
		"\tEins",
		"\t\tZwei",
		"\t\tx\t",
	}

	for _, line := range lines {
		fmt.Printf("%-10q = % 2d columns\n", line, CountColumns([]rune(line), 4))
	}

	// Output:
	// ""         =  0 columns
	// " Eins"    =  5 columns
	// "\t"       =  4 columns
	// "\tEins"   =  8 columns
	// "\t\tZwei" =  12 columns
	// "\t\tx\t"  =  12 columns
}
