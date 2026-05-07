package service
import ("github.com/skip2/go-qrcode")
func GenerateQR(text string)([]byte,error){p,err:=qrcode.Encode(text,qrcode.Medium,256);return p,err}
