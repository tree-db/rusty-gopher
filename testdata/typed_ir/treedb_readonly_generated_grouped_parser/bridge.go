package valuelog

func QualificationParseGroupedFrame(body []byte) (FrameHeader, int, [MaxFrameK+1]uint32, uint32, []byte, error) {
	return parseGroupedFramePayloadAll(body)
}

func QualificationGroupedErrorKind(err error) uint8 {
	if err==nil{return 0}
	if err==ErrCorrupt{return 1}
	return 2
}
