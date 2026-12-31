package rootpublication

// QualificationRootValidateV1 is a transparent same-package observation.
func QualificationRootValidateV1(record DurableRootRecordV1, pageID uint64) error {
	return record.validate(pageID)
}
