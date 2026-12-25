package main

import "testing"

func TestHello(t *testing.T) {

	t.Run("Saying Hello to a person", func(t* testing.T){
		got := Hello("Chris")
		want := "Hello, Chris"

		assertTestCorrect(t, got, want)
	})

	t.Run("Saying Hello to the world", func(t* testing.T){
		got := Hello("")
		want := "Hello, World"

		assertTestCorrect(t, got, want)
	})
}


func assertTestCorrect(t testing.TB, got string, want string){
	t.Helper()
	if got != want{
		t.Errorf("got %q want %q", got, want)
	}
}