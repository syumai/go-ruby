package gruby

import (
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"net/url"
	"time"
)

// The host fixes the relay. Only numeric loopback addresses may use plaintext.
func smtpRelay(raw string) (func(string, []string, []byte) error, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "smtp" && u.Scheme != "smtps") {
		return nil, errors.New("invalid SMTP relay URL")
	}
	host := u.Hostname()
	return func(from string, to []string, data []byte) error {
		conn, err := net.DialTimeout("tcp", u.Host, 5*time.Second)
		if err != nil {
			return err
		}
		defer conn.Close()
		if err = conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
			return err
		}
		cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
		if u.Scheme == "smtps" {
			conn = tls.Client(conn, cfg)
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()
		if u.Scheme == "smtp" {
			if ok, _ := client.Extension("STARTTLS"); ok {
				if err = client.StartTLS(cfg); err != nil {
					return err
				}
			} else if !net.ParseIP(host).IsLoopback() || u.User != nil {
				return errors.New("SMTP requires TLS")
			}
		}
		if u.User != nil {
			pass, _ := u.User.Password()
			if err = client.Auth(smtp.PlainAuth("", u.User.Username(), pass, host)); err != nil {
				return err
			}
		}
		if err = client.Mail(from); err != nil {
			return err
		}
		for _, recipient := range to {
			if err = client.Rcpt(recipient); err != nil {
				return err
			}
		}
		writer, err := client.Data()
		if err != nil {
			return err
		}
		if _, err = writer.Write(data); err != nil {
			return err
		}
		if err = writer.Close(); err != nil {
			return err
		}
		client.Quit()
		return nil
	}, nil
}
