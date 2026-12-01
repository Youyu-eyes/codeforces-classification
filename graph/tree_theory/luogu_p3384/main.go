
package main

import (
	"bufio"
	"fmt"
	"os"
	"math"
)

const (
	inf = 1 << 60
)

var (
	in  *bufio.Reader
	out *bufio.Writer
	MOD int
)

// n := II()
func II() int {
	n := 0
	neg := false

	b, err := in.ReadByte()

	for err == nil && (b < '0' || b > '9') {
		if b == '-' {
			neg = true
			b, err = in.ReadByte()
			break
		}
		b, err = in.ReadByte()
	}

	if err != nil {
		return 0
	}

	for b >= '0' && b <= '9' {
		n = n*10 + int(b-'0')

		b, err = in.ReadByte()
		if err != nil {
			break
		}
	}

	if neg {
		n = -n
	}

	return n
}

// n := IB()
func IB() byte {
	for {
		b, err := in.ReadByte()
		if err != nil {
			return 0
		}
		if b != ' ' && b != '\n' && b != '\t' && b != '\r' {
			return b
		}
	}
}

// n := IF()
func IF() (x float64) {
	fmt.Fscan(in, &x)
	return
}

// s := IS()
func IS() (x string) {
	fmt.Fscan(in, &x)
	return
}

func Print(a ...any)            { fmt.Fprint(out, a...) }
func Println(a ...any)          { fmt.Fprintln(out, a...) }
func Printf(f string, a ...any) { fmt.Fprintf(out, f, a...) }

// ------- 轮子开始 ------- //

func abs[T int | int64 | float64](x T) T {
	if x >= 0 {
		return x
	}
	return -x
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func isqrt(x int) int {
	rt := int(math.Sqrt(float64(x)))
	if rt*rt > x {
		rt--
	}
	return rt
}

// ------- 轮子结束 ------- //

func main() {
	in = bufio.NewReader(os.Stdin)
	out = bufio.NewWriter(os.Stdout)
	defer out.Flush()

	T := 1
	for range T {
		solve()
	}
}
