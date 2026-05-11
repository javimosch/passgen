package main
import ("crypto/rand";"fmt";"math/big";"os";"strconv")
const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}|;:,.<>?"
func main() {
	length := 24
	if len(os.Args) > 1 { if n,err:=strconv.Atoi(os.Args[1]); err==nil && n>0 {length=n} }
	noSpecial := false
	for _,a:=range os.Args { if a=="--no-special"||a=="-n" {noSpecial=true} }
	cs := chars
	if noSpecial { cs = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" }
	pw := make([]byte, length)
	for i:=range pw { n,_:=rand.Int(rand.Reader,big.NewInt(int64(len(cs)))); pw[i]=cs[n.Int64()] }
	fmt.Println(string(pw))
}
