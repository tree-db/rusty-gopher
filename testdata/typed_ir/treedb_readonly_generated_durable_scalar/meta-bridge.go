package page

// QualificationMetaValidateV1 is a transparent same-package observation.
func QualificationMetaValidateV1(meta DurableMetaV1) error { return meta.validate() }
