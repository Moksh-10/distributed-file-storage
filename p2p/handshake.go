package p2p

type HandShakeFunc func(Peer) error

func NoOpHandshakeFunc(Peer) error {
	return nil
}
