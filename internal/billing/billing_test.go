package billing

import (
	"reflect"
	"testing"
)

func TestSplit(t *testing.T) {
	v, e := Split(100, 3)
	if e != nil || !reflect.DeepEqual(v, []int64{34, 33, 33}) {
		t.Fatal(v, e)
	}
	if _, e = Split(1, 0); e == nil {
		t.Fatal("invalid count accepted")
	}
}
