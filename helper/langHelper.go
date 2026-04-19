package helper

func GetName(lang, uz, en string) string {
	if lang == "en" {
		return en
	}
	return uz
}
