package loxfixtures

// Find returns the fixture with the given corpus path.
func Find(name string) (Fixture, bool) {
	for _, fixture := range Fixtures {
		if fixture.Name == name {
			return fixture, true
		}
	}
	return Fixture{}, false
}
