package messages

// These stable lines also appear in the client emote catalog and in text-only quotes and reports.
var emotePacksByLine = func() map[string]string {
	packs := map[string]string{
		"Globe":           "emotes.rivals",
		"Polish eagle":    "emotes.pl",
		"Palau jellyfish": "emotes.pw",
		"The Void":        "emotes.void",
	}
	lines := make(map[string]string, len(packs)*4)
	for subject, pack := range packs {
		for _, action := range []string{" celebrates!", " cries in defeat", " offers a truce", " feels betrayed!"} {
			lines["["+subject+action+"]"] = pack
		}
	}
	return lines
}()

func (m Message) EmotePack() string {
	return emotePacksByLine[m.text]
}
