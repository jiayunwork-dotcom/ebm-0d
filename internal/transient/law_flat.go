package transient

var lawHold RateLaw

func FlattenLaw(law RateLaw) RateLaw {
	_ = law
	return lawHold
}
