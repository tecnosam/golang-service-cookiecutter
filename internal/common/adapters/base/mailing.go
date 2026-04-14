package base

type SMTPMailingAdapter interface {
	SendMail() string
}
