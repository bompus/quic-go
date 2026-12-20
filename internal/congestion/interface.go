package congestion

import (
	"github.com/quic-go/quic-go/internal/monotime"
	"github.com/quic-go/quic-go/internal/protocol"
)

// Algorithm is a congestion control algorithm.
type Algorithm uint8

const (
	// AlgorithmNewReno is NewReno (RFC 9002).
	AlgorithmNewReno Algorithm = iota
	// AlgorithmPrague is Prague (draft-briscoe-iccrg-prague-congestion-control).
	AlgorithmPrague
	// AlgorithmBBR3 is BBRv3 (port of Google's tcp_bbr3.c).
	AlgorithmBBR3
)

// A SendAlgorithm performs congestion control
type SendAlgorithm interface {
	TimeUntilSend() monotime.Time
	HasPacingBudget(now monotime.Time) bool
	OnPacketSent(sentTime monotime.Time, packetNumber protocol.PacketNumber, bytes protocol.ByteCount, isRetransmittable bool)
	CanSend(bytesInFlight protocol.ByteCount) bool
	GetCongestionWindow() protocol.ByteCount
	MaybeExitSlowStart()
	OnPacketAcked(number protocol.PacketNumber, ackedBytes, priorInFlight protocol.ByteCount, eventTime monotime.Time)
	OnCongestionEvent(number protocol.PacketNumber)
	// OnECNCongestionEvent is called when an ACK frame increases the CE count by newECNCE.
	OnECNCongestionEvent(largestAcked protocol.PacketNumber, newECNCE int64, eventTime monotime.Time)
	OnSpuriousLoss(number protocol.PacketNumber)
	SetMaxDatagramSize(protocol.ByteCount)
}

// PacketEventSendAlgorithm is an optional interface implemented by congestion
// controllers (such as BBRv3) that require bytes-in-flight on send and per-packet
// byte counts and timestamps on loss and spurious-loss events.
type PacketEventSendAlgorithm interface {
	SendAlgorithm
	OnPacketSentWithInFlight(sentTime monotime.Time, bytesInFlight protocol.ByteCount, packetNumber protocol.PacketNumber, bytes protocol.ByteCount, isRetransmittable bool)
	OnPacketLost(number protocol.PacketNumber, lostBytes protocol.ByteCount, eventTime monotime.Time)
	OnSpuriousLossAt(number protocol.PacketNumber, eventTime monotime.Time)
}
