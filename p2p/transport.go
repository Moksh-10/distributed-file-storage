package p2p

// remote node
type Peer interface {}

// to handle comm bet nodes 
type Transport interface {
	ListenAndAccept() error
}