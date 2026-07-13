package jwt

var Blacklist = make(map[string]bool)

func AddToBlacklist(token string) {
	Blacklist[token] = true
}

func IsBlacklisted(token string) bool {
	return Blacklist[token]
}
