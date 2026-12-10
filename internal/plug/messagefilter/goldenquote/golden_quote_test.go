package goldenquote

import "testing"

func TestMatch(t *testing.T) {
	model := New()
	input := "/每日亿句"
	if !model.WhetherChoose(input) {
		t.Error("not match")
	}
	t.Log("match success")
}

func TestMatchMiss(t *testing.T) {
	model := New()
	input := "/每日一句"
	if model.WhetherChoose(input) {
		t.Error("match error")
	}
	t.Log("match success miss")
}
