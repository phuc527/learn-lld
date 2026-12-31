package library

type song struct {
	id, title, artist string
	bpm               float64
	notes             string
}

// songs là các giai điệu đã hết hạn bản quyền, viết bằng ký hiệu của parseNote.
var songs = []song{
	{"ode-to-joy", "Khải hoàn ca", "Beethoven", 132, `
		E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 E4:1.5 D4:0.5 D4:2
		E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 D4:1.5 C4:0.5 C4:2`},
	{"twinkle", "Twinkle Twinkle Little Star", "Dân ca Pháp", 132, `
		C4 C4 G4 G4 A4 A4 G4:2 F4 F4 E4 E4 D4 D4 C4:2
		G4 G4 F4 F4 E4 E4 D4:2 G4 G4 F4 F4 E4 E4 D4:2
		C4 C4 G4 G4 A4 A4 G4:2 F4 F4 E4 E4 D4 D4 C4:2`},
	{"frere-jacques", "Kìa con bướm vàng", "Dân ca Pháp", 140, `
		C4 D4 E4 C4 C4 D4 E4 C4 E4 F4 G4:2 E4 F4 G4:2
		G4:0.5 A4:0.5 G4:0.5 F4:0.5 E4 C4 G4:0.5 A4:0.5 G4:0.5 F4:0.5 E4 C4
		C4 G3 C4:2 C4 G3 C4:2`},
	{"fur-elise", "Thư gửi Elise", "Beethoven", 220, `
		E5 D#5 E5 D#5 E5 B4 D5 C5 A4:3 C4 E4 A4 B4:3 E4 G#4 B4 C5:3 E4
		E5 D#5 E5 D#5 E5 B4 D5 C5 A4:3 C4 E4 A4 B4:3 E4 C5 B4 A4:3`},
	{"jingle-bells", "Jingle Bells", "James Lord Pierpont", 200, `
		E4 E4 E4:2 E4 E4 E4:2 E4 G4 C4:1.5 D4:0.5 E4:4
		F4 F4 F4:1.5 F4:0.5 F4 E4 E4 E4:0.5 E4:0.5 E4 D4 D4 E4 D4:2 G4:2
		E4 E4 E4:2 E4 E4 E4:2 E4 G4 C4:1.5 D4:0.5 E4:4
		F4 F4 F4:1.5 F4:0.5 F4 E4 E4 E4:0.5 E4:0.5 G4 G4 F4 D4 C4:4`},
	{"canon", "Canon in D", "Pachelbel", 100, `
		F#5:2 E5:2 D5:2 C#5:2 B4:2 A4:2 B4:2 C#5:2
		D5 F#5 A5 G5 F#5 D5 F#5 E5 D5 B4 D5 A4 G4 B4 A4 G4`},
}
