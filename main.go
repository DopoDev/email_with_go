package main

import (
	"bytes"
	"fmt"
	"text/template"

	"gopkg.in/gomail.v2"
)

type emailConfig struct {
	smtp string
	user string
	port int16
	pass string
}

type sendMail struct {
	from    string
	to      []string
	subject string
}

type Data struct {
	Title   string
	Message string
}

func main() {

	tmpl, err := template.ParseFiles("./public/index_mail.html")

	if err != nil {
		panic(err)
	}

	data := Data{
		Title:   "Hola desde Golang y HTML",
		Message: "Este es el parrafo del HTML, curioso a",
	}

	var body bytes.Buffer

	err = tmpl.Execute(&body, data)
	if err != nil {
		panic(err)
	}

	config := emailConfig{smtp: "smtp.gmail.com", user: "johaoramirez1234@gmail.com", port: 587, pass: "cyab jweq dglc cfgn"}
	sending := sendMail{from: "johaoramirez1234@gmail.com", to: []string{"casaloboblanco@gmail.com", "johaoramirez1234@gmail.com"}, subject: "Hola desde Gomail :D"}

	mail := gomail.NewDialer(config.smtp, int(config.port), config.user, config.pass)

	m := gomail.NewMessage()
	m.SetHeader("From", sending.from)
	m.SetHeader("To", sending.to...)
	m.SetHeader("Subject", sending.subject)
	m.SetBody("text/html", body.String())
	m.Attach("./img/deno.jpg")

	if err := mail.DialAndSend(m); err != nil {
		panic(err)
	}

	fmt.Println("Hola mundo desde Golang :D")
}
