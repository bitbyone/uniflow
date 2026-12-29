package threads

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAQuestionsOptionsKeptAsLabelsAloneStillRead(t *testing.T) {
	var q Question
	if err := json.Unmarshal([]byte(`{"options":["Yes",{"label":"No","detail":"Stop here"}]}`), &q); err != nil {
		t.Fatal(err)
	}
	want := []Option{{Label: "Yes"}, {Label: "No", Detail: "Stop here"}}
	if !reflect.DeepEqual(q.Options, want) || !q.Detailed() {
		t.Fatalf("options %+v", q.Options)
	}
}
