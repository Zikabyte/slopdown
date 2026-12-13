package stats

import "strings"

// stopwords are words too common to be funny. They are English and
// Indonesian, because prompts come in both. Add words here freely. Words
// shorter than three letters are dropped before this list is checked.
var stopwords = wordSet(`
the and for are but not you all any can had her was one our out day get has him his how its let put say she too use
that with have this will your from they know want been good much some time very when come here just like long than
then them these those what which where while who whom why would could should about above after again against also
because before being below between both down during each few further into more most other over same such only own
there their theirs through under until while does did doing done off once out than too can cant dont didnt doesnt
isnt arent wasnt werent wont wouldnt shouldnt couldnt hasnt havent hadnt youre youve youll theyre thats whats lets
need needs using used uses make made makes yes yeah okay now new old see way
yang dan di ke dari ini itu untuk dengan pada adalah dalam tidak akan juga atau saya aku kamu kita kami mereka dia
ada bisa sudah udah belum masih lagi sama agar karena supaya kalau jika tapi tetapi namun saja aja nih dong deh sih
kok ya yg dg sebuah para oleh ia gak nggak ngga gk tdk bukan hanya sebagai secara dapat harus lebih sangat setelah
sebelum ketika sampai antara seperti banyak semua setiap yaitu yakni mau pakai kenapa gimana bagaimana apa siapa
`)

func wordSet(words string) map[string]struct{} {
	set := map[string]struct{}{}
	for _, w := range strings.Fields(words) {
		set[w] = struct{}{}
	}
	return set
}
