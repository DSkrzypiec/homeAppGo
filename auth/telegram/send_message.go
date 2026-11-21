package telegram

import (
	"fmt"
	"net/url"
	"strconv"
)

const teleSendPrefix = "telegram/sendMsg"

// SendMessage sends a text message onto configured Telegram channel in the
// Client. In case when sending message failed then non-nil error would be
// returned. The text is URL-encoded here, so callers pass it as plain text.
func (c *Client) SendMessage(text string) error {
	_, err := c.getRequest(c.sendMessageUrl(text), "sendMessage")
	return err
}

// Telegram rejects requests whose query contains raw spaces with an HTML 400
// from its front proxy, so every parameter has to be encoded.
func (c *Client) sendMessageUrl(text string) string {
	params := url.Values{}
	params.Set("chat_id", strconv.FormatInt(c.channelId, 10))
	params.Set("text", text)
	return fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage?%s",
		c.botToken, params.Encode())
}
