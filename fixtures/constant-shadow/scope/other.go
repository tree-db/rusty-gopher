package scope

func AcrossFile() (int, int, int) {
	before := Across
	{
		Across := 19
		return before, Across, int(Public)
	}
}
