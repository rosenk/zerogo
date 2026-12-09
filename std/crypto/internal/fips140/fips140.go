package fips140

const Enabled = false

func RecordApproved()    {}
func RecordNonApproved() {}

func CAST(name string, f func() error) {
	if Enabled {
		if err := f(); err != nil {
			panic("fips140: self-test failed: " + name)
		}
	}
}
