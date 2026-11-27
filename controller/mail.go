package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
)

func notifyRelease(c Config, version string) error {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return nil
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "465"
	}
	from, e := mail.ParseAddress(os.Getenv("SMTP_FROM"))
	if e != nil {
		return e
	}
	to, e := mail.ParseAddressList(os.Getenv("SMTP_TO"))
	if e != nil {
		return e
	}
	conn, e := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", net.JoinHostPort(host, port), &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if e != nil {
		return e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	cl, e := smtp.NewClient(conn, host)
	if e != nil {
		return e
	}
	defer cl.Close()
	if user := os.Getenv("SMTP_USER"); user != "" {
		pw, e := os.ReadFile(os.Getenv("SMTP_PASSWORD_FILE"))
		if e != nil {
			return e
		}
		if e = cl.Auth(smtp.PlainAuth("", user, strings.TrimRight(string(pw), "\r\n"), host)); e != nil {
			return e
		}
	}
	if e = cl.Mail(from.Address); e != nil {
		return e
	}
	for _, a := range to {
		if e = cl.Rcpt(a.Address); e != nil {
			return e
		}
	}
	out, e := cl.Data()
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(out, "From: %s\r\nSubject: Apollo release synced\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nApp: %s\r\nCluster: %s\r\nNamespace: %s\r\nRelease: %s\r\nConfigMap targets reconciled: %d\r\n", from.Address, c.AppId, c.Cluster, c.Namespace, version, len(c.Targets))
	if e != nil {
		return e
	}
	return out.Close()
}
