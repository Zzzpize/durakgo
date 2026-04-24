package durakonline

type Kind string

const (
	KindEmpty   Kind = ""
	KindFriend  Kind = "FRIEND"
	KindRequest Kind = "REQUEST"
	KindInvite  Kind = "INVITE"
)

type Group string

const (
	GroupEmpty Group = ""
	GroupSmile Group = "smile"
	GroupFrame Group = "frame"
	GroupShirt Group = "shirt"
)

type Server string

const (
	ServerDiamond     Server = "u0"
	ServerSapphire    Server = "u1"
	ServerRuby        Server = "u2"
	ServerEmerald     Server = "u3"
	ServerAmethyst    Server = "u4"
	ServerAquamarine  Server = "u5"
	ServerTopaz       Server = "u6"
	ServerOpal        Server = "u7"
	ServerAmber       Server = "u8"
	ServerJade        Server = "u9"
	ServerOnyx        Server = "uA"
	ServerLazurite    Server = "uB"
	ServerPearls      Server = "uC"
	ServerAlexandrite Server = "uD"
)
