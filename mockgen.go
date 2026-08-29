//go:build gomock || generate

package quic

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_send_conn_test.go github.com/cxio/quic-wtls SendConn"
type SendConn = sendConn

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_raw_conn_test.go github.com/cxio/quic-wtls RawConn"
type RawConn = rawConn

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_sender_test.go github.com/cxio/quic-wtls Sender"
type Sender = sender

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_stream_sender_test.go github.com/cxio/quic-wtls StreamSender"
type StreamSender = streamSender

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_stream_control_frame_getter_test.go github.com/cxio/quic-wtls StreamControlFrameGetter"
type StreamControlFrameGetter = streamControlFrameGetter

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_stream_frame_getter_test.go github.com/cxio/quic-wtls StreamFrameGetter"
type StreamFrameGetter = streamFrameGetter

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_frame_source_test.go github.com/cxio/quic-wtls FrameSource"
type FrameSource = frameSource

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_ack_frame_source_test.go github.com/cxio/quic-wtls AckFrameSource"
type AckFrameSource = ackFrameSource

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_sealing_manager_test.go github.com/cxio/quic-wtls SealingManager"
type SealingManager = sealingManager

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_unpacker_test.go github.com/cxio/quic-wtls Unpacker"
type Unpacker = unpacker

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_packer_test.go github.com/cxio/quic-wtls Packer"
type Packer = packer

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_conn_runner_test.go github.com/cxio/quic-wtls ConnRunner"
type ConnRunner = connRunner

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cxio/quic-wtls -destination mock_packet_handler_test.go github.com/cxio/quic-wtls PacketHandler"
type PacketHandler = packetHandler

//go:generate sh -c "go tool mockgen -typed -package quic -self_package github.com/cxio/quic-wtls -self_package github.com/cxio/quic-wtls -destination mock_packetconn_test.go net PacketConn"
