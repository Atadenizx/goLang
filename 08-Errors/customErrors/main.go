package main

type CoffeError string

func (e CoffeError) Error() string {
	return string(e)
}

func main() {

}
