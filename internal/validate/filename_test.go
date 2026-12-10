package validate

import "testing"

func TestValidateFilename(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"manual.pdf", false},
		{"DEC-10-ULKMA-B-D", false},
		{"ALL-IN-1_Office_Server", false},
		{"VMS_Internals & Data_Structures", false},
		{"User's_Guide_(Volume_1)", false},
		{"DCL_Dictionary [Volume 1]", false},
		{"VSI_RTL_STR$.pdf", false},
		{"Español", false},
		{"FRANÇAIS", false},
		{"file*name.pdf", true},
		{"file:name.pdf", true},
		{"file?name.pdf", true},
		{"file@name.pdf", true},
		{"file name.pdf", false},
		{"", true},
		{".", true},
		{"..", true},
		{"bad\nname.pdf", true},
		{"bad\xffname.pdf", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFilename(tt.name)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFilename(%q) error = %v, wantErr %v",
					tt.name, err, tt.wantErr)
			}
		})
	}
}
