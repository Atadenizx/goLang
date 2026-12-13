package main

import (
	"fmt"
	"sync"
	"time"
)

type BankAccount struct {
	balance int
	mutex   sync.Mutex
}

func (b *BankAccount) Deposit(amount int) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.balance += amount

	fmt.Println("deposit:", amount)
}

func (b *BankAccount) Withdraw(amount int) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if amount > b.balance {
		return fmt.Errorf(
			"insufficient funds: requested %d, available %d",
			amount,
			b.balance,
		)
	}

	b.balance -= amount

	fmt.Println("withdraw:", amount)

	return nil
}

func (b *BankAccount) Balance() int {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	return b.balance
}

func main() {
	var wg sync.WaitGroup

	bankAcc := BankAccount{
		balance: 100,
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(amount int) {
			defer wg.Done()
			time.Sleep(time.Duration(amount) * time.Millisecond)

			bankAcc.Deposit(amount)
		}(i + 1)
	}

	wg.Wait()
	fmt.Println(bankAcc.Balance())

}
