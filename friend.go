package durakonline

type Friend struct {
	client *Client
}

func (f *Friend) Accept(friendID int) error {
	return f.client.Send(map[string]interface{}{
		"command": "friend_accept",
		"id":      friendID,
	})
}
func (f *Friend) Delete(friendID int) (map[string]interface{}, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "friend_delete",
		"id":      friendID,
	}); err != nil {
		return nil, err
	}
	return f.client.GetData("fl_delete")
}
func (f *Friend) SendRequest(userID int) (map[string]interface{}, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "friend_request",
		"id":      userID,
	}); err != nil {
		return nil, err
	}
	return f.client.Listen()
}
func (f *Friend) GetList() ([]*FriendInfo, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "friend_list",
	}); err != nil {
		return nil, err
	}

	var friends []*FriendInfo
	for {
		data, err := f.client.Listen()
		if err != nil {
			return nil, err
		}
		cmd, _ := data["command"].(string)
		if cmd == "img_msg_price" {
			break
		}
		if cmd == "fl_update" {
			fi, err := decodeAs[FriendInfo](data)
			if err == nil {
				friends = append(friends, fi)
			}
		}
	}
	return friends, nil
}
func (f *Friend) SendMessage(content string, to int) (*Message, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "send_user_msg",
		"msg":     content,
		"to":      to,
	}); err != nil {
		return nil, err
	}
	resp, err := f.client.GetData("user_msg")
	if err != nil {
		return nil, err
	}
	return decodeAs[Message](resp)
}
func (f *Friend) DeleteMessage(messageID int) (*Message, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "delete_msg",
		"msg_id":  messageID,
	}); err != nil {
		return nil, err
	}
	resp, err := f.client.GetData("user_msg")
	if err != nil {
		return nil, err
	}
	return decodeAs[Message](resp)
}
func (f *Friend) GetConversation(userID int) (*Conversation, error) {
	if err := f.client.Send(map[string]interface{}{
		"command": "get_conversation",
		"id":      userID,
	}); err != nil {
		return nil, err
	}
	resp, err := f.client.GetData("conversation")
	if err != nil {
		return nil, err
	}
	return decodeAs[Conversation](resp)
}
