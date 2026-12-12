//go:build !goexperiment.simd || !amd64 || tmi_portable

package tmi

import "bytes"

func parseChannelMessage(line []byte, msg *IRCMessage) bool {
	const server = ":tmi.twitch.tv "
	isServer := len(line) >= len(server) && string(line[:len(server)]) == server
	end := len(server) - 1
	if !isServer {
		end = bytes.IndexByte(line, ' ')
	}
	if end < 2 {
		return false
	}
	command := line[end+1:]
	var cmd string
	if len(command) >= 9 && string(command[:8]) == "PRIVMSG " && command[8] == '#' {
		cmd = "PRIVMSG"
	} else {
		i := bytes.IndexByte(command, ' ')
		if i < 1 || i+1 >= len(command) || command[i+1] != '#' {
			return false
		}
		cmd = commonCommand(command[:i])
		if cmd == "" {
			return false
		}
	}
	channel := command[len(cmd)+1:]
	j := bytes.IndexByte(channel, ' ')
	if j < 1 || j+1 >= len(channel) || channel[j+1] != ':' {
		return false
	}
	prefix := line[1:end:end]
	if isServer {
		msg.Prefix.Host = prefix
	} else {
		parsePrefix(prefix, &msg.Prefix)
	}
	msg.Command = cmd
	msg.Channel = channel[:j:j]
	msg.Params = channel[j+1:]
	msg.Text = channel[j+2:]
	return true
}
