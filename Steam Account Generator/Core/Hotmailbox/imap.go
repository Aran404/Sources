package hotmailbox

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
)

func GetLink(retries int, combo, creationID string) (string, error) {
	Email, Password := strings.Split(combo, ":")[0], strings.Split(combo, ":")[1]

	c, err := client.DialTLS("outlook.office365.com:993", nil)

	if err != nil {
		return "", err
	}

	defer c.Logout()

	if err := c.Login(Email, Password); err != nil {
		return "", err
	}

	if _, err := c.Select("INBOX", false); err != nil {
		return "", fmt.Errorf("failed to select mailbox %v: %v", "INBOX", err)
	}

	for i := 0; i < retries; i++ {
		criteria := imap.NewSearchCriteria()
		criteria.Header.Set("From", "noreply@steampowered.com")
		criteria.Header.Set("To", Email)

		criteria.WithFlags = []string{"\\Recent"}
		criteria.WithoutFlags = []string{"\\Seen"}
		criteria.Larger = 0

		msgSeqNums, err := c.Search(criteria)

		if err != nil {
			return "", err
		}

		if len(msgSeqNums) == 0 {
			time.Sleep(5 * time.Second)
			continue

		} else {
			seqset := new(imap.SeqSet)
			seqset.AddNum(msgSeqNums...)

			messages := make(chan *imap.Message, len(msgSeqNums))
			fetchErr := make(chan error, 1)

			fetchErr <- c.Fetch(seqset, []imap.FetchItem{imap.FetchRFC822}, messages)

			if err = <-fetchErr; err != nil {
				return "", err
			}

			for msg := range messages {
				var section imap.BodySectionName

				r := msg.GetBody(&section)

				mr, err := mail.CreateReader(r)

				if err != nil {
					return "", err
				}

				part, err := mr.NextPart()

				if err != nil {
					return "", err
				}

				b, err := io.ReadAll(part.Body)

				if err != nil {
					return "", err
				}

				if strings.Contains(string(b), "https://store.steampowered.com/account/newaccountverification") {
					stoken := strings.Split(strings.Split(string(b), "stoken=")[1], `&`)[0]
					return "https://store.steampowered.com/account/newaccountverification?stoken=" + stoken + "&" + "creationid=" + creationID, nil
				}
			}
		}
	}

	return "", errors.New("no verification email found")
}
