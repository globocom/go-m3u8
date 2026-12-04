package playlist_test

import (
	"os"
	"testing"

	m3u8 "github.com/globocom/go-m3u8"
	"github.com/globocom/go-m3u8/internal"
	"github.com/stretchr/testify/assert"

	p "github.com/globocom/go-m3u8/playlist"
)

func TestVersionValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	version := playlist.VersionValue()
	assert.Equal(t, version, "3")
}

func TestVersionIntValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	version, err := playlist.VersionIntValue()
	assert.NoError(t, err)
	assert.Equal(t, 3, version)
}

func TestVersionIntValueMissingTag(t *testing.T) {
	file, _ := os.Open("./../mocks/media/multivariant.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	version, err := playlist.VersionIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, version)
}

func TestVersionIntValueInvalidValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.VersionTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	node.HLSElement.Attrs["#EXT-X-VERSION"] = "abc"

	version, err := playlist.VersionIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, version)
}

func TestVersionTag(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.VersionTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	assert.Equal(t, node.HLSElement.Attrs["#EXT-X-VERSION"], "3")
}

func TestMediaSequenceValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	mediaSequence := playlist.MediaSequenceValue()
	assert.Equal(t, mediaSequence, "364042169")
}

func TestMediaSequenceIntValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	mediaSequence, err := playlist.MediaSequenceIntValue()
	assert.NoError(t, err)
	assert.Equal(t, 364042169, mediaSequence)
}

func TestMediaSequenceIntValueMissingTag(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/multivariant.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	mediaSequence, err := playlist.MediaSequenceIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, mediaSequence)
}

func TestMediaSequenceIntValueInvalidValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.MediaSequenceTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	node.HLSElement.Attrs["#EXT-X-MEDIA-SEQUENCE"] = "abc"

	mediaSequence, err := playlist.MediaSequenceIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, mediaSequence)
}

func TestMediaSequenceTag(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.MediaSequenceTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	assert.Equal(t, node.HLSElement.Attrs["#EXT-X-MEDIA-SEQUENCE"], "364042169")
}

func TestDiscontinuitySequenceValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withDiscontinuity.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	discSequence := playlist.DiscontinuitySequenceValue()
	assert.Equal(t, discSequence, "87498")
}

func TestDiscontinuitySequenceIntValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withDiscontinuity.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	discSequence, err := playlist.DiscontinuitySequenceIntValue()
	assert.NoError(t, err)
	assert.Equal(t, 87498, discSequence)
}

func TestDiscontinuitySequenceIntValueMissingTag(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/multivariant.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	discSequence, err := playlist.DiscontinuitySequenceIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, discSequence)
}

func TestDiscontinuitySequenceIntValueInvalidValue(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withDiscontinuity.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.DiscontinuitySequenceTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	node.HLSElement.Attrs["#EXT-X-DISCONTINUITY-SEQUENCE"] = "abc"

	discSequence, err := playlist.DiscontinuitySequenceIntValue()
	assert.Error(t, err)
	assert.Equal(t, 0, discSequence)
}

func TestDiscontinuitySequenceTag(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withDiscontinuity.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.DiscontinuitySequenceTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	assert.Equal(t, node.HLSElement.Attrs["#EXT-X-DISCONTINUITY-SEQUENCE"], "87498")
}

func TestVariableDefineTag(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/withQueryParam.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node, found := playlist.VariableDefineTag()
	assert.True(t, found)
	assert.NotNil(t, node)
	assert.Equal(t, node.HLSElement.Attrs["QUERYPARAM"], "stream_id")
}

func TestVariants(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/multivariant.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.Variants()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 8)
}

func TestVariantsHeightFilter(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/multivariant.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	playlist.FilterByMaxHeight(720)
	nodes := playlist.Variants()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 7)
}

func TestMediaGroups(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/withClosedCaptionGroups.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	mediaGroups := playlist.MediaGroups()
	assert.Len(t, mediaGroups, 4)
	assert.Equal(t, mediaGroups[0].HLSElement.Attrs["TYPE"], "AUDIO")
	assert.Equal(t, mediaGroups[3].HLSElement.Attrs["TYPE"], "CLOSED-CAPTIONS")
}

func TestKeyframes(t *testing.T) {
	file, _ := os.Open("./../mocks/multivariant/withAudioGroups.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	keyframes := playlist.Keyframes()
	assert.Len(t, keyframes, 4)
	assert.Equal(t, keyframes[0].HLSElement.Attrs["URI"], "keyframes/channel-video=558976.m3u8?dvr_window_length=120")
	assert.Equal(t, keyframes[3].HLSElement.Attrs["URI"], "keyframes/channel-video=3442944.m3u8?dvr_window_length=120")
}

func TestSegments(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.Segments()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 27)
}

func TestEncryptionTags(t *testing.T) {
	file, _ := os.Open("./../mocks/media/encryption/withAES128.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.EncryptionTags()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 1)
	assert.Equal(t, nodes[0].HLSElement.Attrs["METHOD"], "AES-128")
	assert.Equal(t, nodes[0].HLSElement.Attrs["URI"], "https://example.com/keys/key1.bin")
	assert.Equal(t, nodes[0].HLSElement.Attrs["IV"], "0x0123456789abcdef0123456789abcdef")
}

func TestCueOutEvents(t *testing.T) {
	file, _ := os.Open("./../mocks/media/scte35/withCompleteAdBreak.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.CueOutEvents()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 1)
	assert.Equal(t, nodes[0].HLSElement.Attrs["#EXT-X-CUE-OUT"], "60.033333")
}

func TestCueInEvents(t *testing.T) {
	file, _ := os.Open("./../mocks/media/scte35/withCompleteAdBreak.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.CueInEvents()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 1)
	assert.Equal(t, nodes[0].HLSElement.Attrs["#EXT-X-CUE-IN"], "")
}

func TestBreaks(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.Breaks()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 1)
	assert.Equal(t, nodes[0].HLSElement.Attrs["SCTE35-OUT"], "0xFC3025000000000BB802FFF01405000000017FEFFFE86CE9387E0052717800010000000097E91FE5")
}

func TestSCTE35InTags(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	nodes := playlist.SCTE35InTags()
	assert.NotNil(t, nodes)
	assert.Len(t, nodes, 1)
	assert.Equal(t, nodes[0].HLSElement.Attrs["SCTE35-IN"], "0xFC3025000000000BB802FFF01405000000017F6FFFE8BF5AB07E00000000000100000000E7CF6C5A")
}

func TestComment(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	node := playlist.Comment("## Created with Unified Streaming Platform")
	assert.NotNil(t, node)
	assert.Equal(t, node.HLSElement.Attrs["Comment"], "## Created with Unified Streaming Platform  (version=1.14.4-30793)")
}

func TestFindSegmentInsideAdBreak(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// #EXTINF:5.3, no desc
	// channel-audio_1=96000-video=3442944-364042175.ts
	adBreakSegment := playlist.Segments()[6]
	assert.Equal(t, adBreakSegment.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042175.ts")

	// #EXT-X-DATERANGE:ID="1-1747402436",START-DATE="2025-05-16T13:33:56.266666Z",PLANNED-DURATION=60.033333,SCTE35-OUT=0xFC3025000000000BB802FFF01405000000017FEFFFE86CE9387E0052717800010000000097E91FE5
	expectedAdBreak := &internal.Node{
		HLSElement: &internal.HLSElement{
			Name: "DateRange",
			Attrs: map[string]string{
				"ID":               "1-1747402436",
				"START-DATE":       "2025-05-16T13:33:56.266666Z",
				"PLANNED-DURATION": "60.033333",
				"SCTE35-OUT":       "0xFC3025000000000BB802FFF01405000000017FEFFFE86CE9387E0052717800010000000097E91FE5",
			},
		},
	}

	adBreak, _ := playlist.FindNodeInsideAdBreak(adBreakSegment)

	assert.NotNil(t, adBreak)
	assert.Equal(t, adBreak.HLSElement.Name, expectedAdBreak.HLSElement.Name)
	assert.Equal(t, adBreak.HLSElement.URI, expectedAdBreak.HLSElement.URI)
	assert.Equal(t, adBreak.HLSElement.Attrs["SCTE35-OUT"], expectedAdBreak.HLSElement.Attrs["SCTE35-OUT"])
}

func TestFindSegmentOutsideAdBreak(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// after break
	// #EXTINF:2.8666, no desc
	// channel-audio_1=96000-video=3442944-364042187.ts
	afterBreakSegment := playlist.Segments()[18]
	assert.Equal(t, afterBreakSegment.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042187.ts")

	// before break
	// #EXTINF:4.3, no desc
	// channel-audio_1=96000-video=3442944-364042174.ts
	beforeBreakSegment := playlist.Segments()[5]
	assert.Equal(t, beforeBreakSegment.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042174.ts")

	afterAdBreak, _ := playlist.FindNodeInsideAdBreak(afterBreakSegment)
	beforeAdBreak, _ := playlist.FindNodeInsideAdBreak(beforeBreakSegment)

	assert.Nil(t, afterAdBreak)
	assert.Nil(t, beforeAdBreak)
}

func TestFindLastAdBreak(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withMultipleBreaks.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// Expected: last Ad Break present in the manifest
	expectedAdBreak := &internal.Node{
		HLSElement: &internal.HLSElement{
			Name: "DateRange",
			Attrs: map[string]string{
				"START-DATE":       "2025-05-23T19:28:34.299999Z",
				"PLANNED-DURATION": "20",
				"SCTE35-OUT":       "0xFC3025000000000BB800FFF01405F000A7E57FEFFED43025D0FE001B7740000101010000CE90B6B7",
			},
		},
	}

	lastAdBreak, found := playlist.FindLastAdBreak()

	assert.True(t, found)
	assert.NotNil(t, lastAdBreak)
	assert.Equal(t, expectedAdBreak.HLSElement.Name, lastAdBreak.HLSElement.Name)
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["START-DATE"], lastAdBreak.HLSElement.Attrs["START-DATE"])
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["PLANNED-DURATION"], lastAdBreak.HLSElement.Attrs["PLANNED-DURATION"])
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["SCTE35-OUT"], lastAdBreak.HLSElement.Attrs["SCTE35-OUT"])
}

func TestFindPreviousAdBreak(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withMultipleBreaks.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// Expected: previous Ad Break present in the manifest
	expectedAdBreak := &internal.Node{
		HLSElement: &internal.HLSElement{
			Name: "DateRange",
			Attrs: map[string]string{
				"START-DATE":       "2025-05-23T19:27:50.133333Z",
				"PLANNED-DURATION": "20",
				"SCTE35-OUT":       "0xFC3025000000000BB800FFF01405F000A7E47FEFFED3F37E78FE001B7740000101010000F8ED5643",
			},
		},
	}

	previousAdBreak, found := playlist.FindSecondLastAdBreak()

	assert.True(t, found)
	assert.NotNil(t, previousAdBreak)
	assert.Equal(t, expectedAdBreak.HLSElement.Name, previousAdBreak.HLSElement.Name)
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["START-DATE"], previousAdBreak.HLSElement.Attrs["START-DATE"])
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["PLANNED-DURATION"], previousAdBreak.HLSElement.Attrs["PLANNED-DURATION"])
	assert.Equal(t, expectedAdBreak.HLSElement.Attrs["SCTE35-OUT"], previousAdBreak.HLSElement.Attrs["SCTE35-OUT"])
}

func TestFindBreakInsideAdBreak(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withBreakInsideBreak.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// #EXT-X-DATERANGE:ID="3221225473-1759410641",START-DATE="2025-10-02T13:10:41.833333Z",PLANNED-DURATION=30.1,SCTE35-OUT=0xFC3025000000000BB800FFF01405C00000017FEFFE985E1280FE00295608C96700020000B3EA4CB2
	adBreakNode := playlist.Breaks()[1]

	// #EXT-X-DATERANGE:ID="3221225472-1759410611",START-DATE="2025-10-02T13:10:11.633333Z",PLANNED-DURATION=120.6,SCTE35-OUT=0xFC3025000000000BB800FFF01405C00000007FEFFE983499507E00A59E70C93D00020000DCB63D42
	previousAdBreak := &internal.Node{
		HLSElement: &internal.HLSElement{
			Name: "DateRange",
			Attrs: map[string]string{
				"ID":               "3221225472-1759410611",
				"START-DATE":       "2025-10-02T13:10:11.633333Z",
				"PLANNED-DURATION": "120.6",
				"SCTE35-OUT":       "0xFC3025000000000BB800FFF01405C00000007FEFFE983499507E00A59E70C93D00020000DCB63D42",
			},
		},
	}

	// The AD Break returned must be the previous one, not the same as the provided node
	adBreak, found := playlist.FindNodeInsideAdBreak(adBreakNode)

	assert.True(t, found)
	assert.NotNil(t, adBreak)
	assert.Equal(t, adBreak.HLSElement.Name, previousAdBreak.HLSElement.Name)
	assert.Equal(t, adBreak.HLSElement.Attrs["START-DATE"], previousAdBreak.HLSElement.Attrs["START-DATE"])
}

func TestFindPreviousSegment(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	// #EXTINF:5.3, no desc
	// channel-audio_1=96000-video=3442944-364042175.ts
	segment := playlist.Segments()[6]
	assert.Equal(t, segment.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042175.ts")

	// previous segment
	// #EXTINF:4.3, no desc
	// channel-audio_1=96000-video=3442944-364042174.ts
	expectedPreviousSegment := playlist.Segments()[5]
	assert.Equal(t, expectedPreviousSegment.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042174.ts")

	previousSegment := playlist.FindPreviousSegment(segment)
	assert.NotNil(t, previousSegment)
	assert.Equal(t, previousSegment.HLSElement.Name, expectedPreviousSegment.HLSElement.Name)
	assert.Equal(t, previousSegment.HLSElement.URI, expectedPreviousSegment.HLSElement.URI)

	// Test previous segment for a CueIn event
	cueInNode := playlist.CueInEvents()[0]
	previousSegmentToCueIn := playlist.FindPreviousSegment(cueInNode)
	assert.NotNil(t, previousSegmentToCueIn)
	assert.Equal(t, previousSegmentToCueIn.HLSElement.Name, "ExtInf")
	assert.Equal(t, previousSegmentToCueIn.HLSElement.URI, "channel-audio_1=96000-video=3442944-364042186.ts")
	assert.Equal(t, previousSegmentToCueIn.HLSElement.Attrs["Duration"], "6.7333")
}

func TestIsSegment(t *testing.T) {
	file, _ := os.Open("./../mocks/media/media.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	segmentNode := playlist.Segments()[0]
	versionNode, _ := playlist.VersionTag()

	isSegment := p.IsSegment(segmentNode)
	isNotSegment := p.IsSegment(versionNode)

	assert.True(t, isSegment)
	assert.False(t, isNotSegment)
}

func TestRemoveInvalidBreakTags(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withInvalidBreaks.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	adBreaks := playlist.Breaks()
	assert.Len(t, adBreaks, 1)

	cueOuts := playlist.CueOutEvents()
	assert.Len(t, cueOuts, 1)

	cueIns := playlist.CueInEvents()
	assert.Len(t, cueIns, 1)

	PDTs := playlist.ProgramDateTimeTags()
	assert.Len(t, PDTs, 3)

	playlist.TrimInvalidBreaks()

	// Verify that the ad break has been removed
	updatedAdBreaks := playlist.Breaks()
	assert.Len(t, updatedAdBreaks, 0)

	updatedCueOuts := playlist.CueOutEvents()
	assert.Len(t, updatedCueOuts, 0)

	updatedCueIns := playlist.CueInEvents()
	assert.Len(t, updatedCueIns, 0)

	updatedPDTs := playlist.ProgramDateTimeTags()
	assert.Len(t, updatedPDTs, 1)
}

func TestRemoveInvalidBreakTagsForDuplicatedBreaks(t *testing.T) {
	file, _ := os.Open("./../mocks/media/withDuplicatedBreaks.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	adBreaks := playlist.Breaks()
	assert.Len(t, adBreaks, 2)

	cueOuts := playlist.CueOutEvents()
	assert.Len(t, cueOuts, 2)

	PDTs := playlist.ProgramDateTimeTags()
	assert.Len(t, PDTs, 3)

	cueIns := playlist.CueInEvents()
	assert.Len(t, cueIns, 2)

	playlist.TrimInvalidBreaks()

	updatedAdBreaks := playlist.Breaks()
	assert.Len(t, updatedAdBreaks, 1)

	updatedCueOuts := playlist.CueOutEvents()
	assert.Len(t, updatedCueOuts, 1)

	updatedCueIns := playlist.CueInEvents()
	assert.Len(t, updatedCueIns, 1)

	updatedPDTs := playlist.ProgramDateTimeTags()
	assert.Len(t, updatedPDTs, 3)
}

func TestRemoveProgramStartDuplicatedBreak(t *testing.T) {
	expectedAfter, err := os.ReadFile("./../mocks/media/withProgramStartDuplicatedBreakTrimmed.m3u8")
	assert.NoError(t, err)

	file, _ := os.Open("./../mocks/media/withProgramStartDuplicatedBreak.m3u8")
	playlist, err := m3u8.ParsePlaylist(file)
	assert.NoError(t, err)

	playlist.TrimInvalidBreaks()

	after, err := m3u8.EncodePlaylist(playlist)
	assert.NoError(t, err)
	assert.Equal(t, string(expectedAfter), after)
}
