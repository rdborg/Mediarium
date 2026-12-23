package parser_test

import "testing"

// Names that are easy to get wrong: numbers that are titles, a second repack,
// HDR and Dolby Vision tags together, daily shows, anime and season packs.
func TestCorpusTrickyNames(t *testing.T) {
	runCorpus(t, []corpusCase{
		{"Movie.Name.2020.REPACK2.1080p.WEB-DL.DDP5.1.H.264-GRP", "title=Movie Name; year=2020; repack=true"},
		{"Movie.Name.2020.REPACK.1080p.WEB-DL.DDP5.1.H.264-GRP", "repack=true"},
		{"Movie.Name.2020.1080p.WEB-DL.DDP5.1.H.264-GRP", "repack=false; proper=false"},
		{"2012.2009.1080p.BluRay.x264-GRP", "title=2012; year=2009; res=1080p"},
		{"1917.2019.1080p.BluRay.x264-GRP", "title=1917; year=2019"},
		{"Blade.Runner.2049.2017.1080p.BluRay.x264-GRP", "title=Blade Runner 2049; year=2017"},
		{"Dune.Part.Two.2024.2160p.UHD.BluRay.REMUX.HDR.DV.HEVC.TrueHD.7.1.Atmos-GRP", "title=Dune Part Two; year=2024; res=2160p; src=Remux; hdr=Dolby Vision; codec=x265"},
		{"Movie.Name.2020.2160p.BluRay.HDR10+.HEVC", "year=2020; hdr=HDR10+; res=2160p"},
		{"The.Mandalorian.S02E08.Chapter.16.The.Rescue.2160p.DSNP.WEB-DL.DDP5.1.Atmos.DV.HDR.H.265-GRP", "title=The Mandalorian; s=2; e=8; res=2160p; src=WEB-DL; group=GRP"},
		{"The.Daily.Show.2024.03.15.Tom.Hanks.1080p.WEB.h264-GRP", "title=The Daily Show; air=2024-03-15; res=1080p"},
		{"Show.Name.15.03.2024.720p.HDTV", "title=Show Name; air=2024-03-15; src=HDTV"},
		{"[SubsPlease] One Piece - 1085 (1080p) [ABCD1234].mkv", "title=One Piece; abs=1085; res=1080p; group=SubsPlease"},
		{"Show.Name.S01-S05.COMPLETE.720p.BluRay", "title=Show Name; s=1; sto=5; src=BluRay"},
		{"S.W.A.T.2017.S01E01.1080p.WEB-DL", "year=2017; s=1; e=1"},
		{"9-1-1.S01E01.1080p.WEB-DL", "title=9-1-1; s=1; e=1"},
		{"24.S01E01.720p.HDTV", "title=24; s=1; e=1"},
		{"Show.Name.S01E01v2.720p.HDTV", "title=Show Name; s=1; e=1"},
		{"Show.Name.1x01-1x03.720p", "title=Show Name; s=1; eps=1,2,3"},
	})
}
