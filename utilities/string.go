package utilities

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

func GenerateUUID() string {
	return uuid.New().String()
}

func ChunkText(text string, maxWords int) []string {
    // Pisah teks berdasarkan paragraf (dua atau lebih newline)
    paragraphs := regexp.MustCompile(`\n{2,}`).Split(text, -1)

    var chunks []string
    var currentChunk []string
    wordCount := 0

    for _, para := range paragraphs {
        para = strings.TrimSpace(para)
        if para == "" {
            continue
        }

        // Hitung kata di paragraf
        paraWords := strings.Fields(para)

        // Kalau paragraf lebih panjang dari maxWords, split per kalimat
        if len(paraWords) > maxWords {
            // Pisah paragraf jadi kalimat (pakai titik, tanda tanya, tanda seru)
            sentences := regexp.MustCompile(`(?m)([^.!?]+[.!?])`).FindAllString(para, -1)
            for _, sentence := range sentences {
                sentence = strings.TrimSpace(sentence)
                sentenceWords := strings.Fields(sentence)

                // Jika kalimat panjang, langsung chunk saja
                if len(sentenceWords) >= maxWords {
                    // split kalimat panjang ini jadi beberapa chunk
                    for i := 0; i < len(sentenceWords); i += maxWords {
                        end := i + maxWords
                        if end > len(sentenceWords) {
                            end = len(sentenceWords)
                        }
                        chunks = append(chunks, strings.Join(sentenceWords[i:end], " "))
                    }
                    continue
                }

                // Tambahkan kalimat ke chunk berjalan jika tidak melebihi maxWords
                if wordCount+len(sentenceWords) > maxWords {
                    chunks = append(chunks, strings.Join(currentChunk, " "))
                    currentChunk = []string{sentence}
                    wordCount = len(sentenceWords)
                } else {
                    currentChunk = append(currentChunk, sentence)
                    wordCount += len(sentenceWords)
                }
            }
        } else {
            // Jika paragraf cukup kecil, tambahkan ke chunk berjalan
            if wordCount+len(paraWords) > maxWords {
                // simpan chunk saat ini, mulai chunk baru
                chunks = append(chunks, strings.Join(currentChunk, " "))
                currentChunk = []string{para}
                wordCount = len(paraWords)
            } else {
                currentChunk = append(currentChunk, para)
                wordCount += len(paraWords)
            }
        }
    }

    // Simpan chunk terakhir jika ada
    if len(currentChunk) > 0 {
        chunks = append(chunks, strings.Join(currentChunk, " "))
    }

    return chunks
}

func SanitizeUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}

	// Ganti karakter invalid dengan spasi
	var b strings.Builder
	for i, r := range s {
		if r == utf8.RuneError {
			_, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 {
				b.WriteRune(' ') // ganti karakter invalid
				continue
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}