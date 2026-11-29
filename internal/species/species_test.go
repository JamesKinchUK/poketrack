package species

import "testing"

func TestDex(t *testing.T) {
	if len(names) != 649 {
		t.Fatal(len(names))
	}
	for n, id := range map[string]int{"Bulbasaur": 1, "Mew": 151, "Celebi": 251, "Deoxys": 386, "Arceus": 493, "Genesect": 649, "Metagross": 376, "Farfetch’d": 83, "Nidoran Female": 29, "Mudkip": 258} {
		if ID(n) != id {
			t.Fatal(n, ID(n), id)
		}
	}
}
