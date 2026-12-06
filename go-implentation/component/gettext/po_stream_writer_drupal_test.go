// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Gettext/PoStreamWriterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package gettext_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/gettext"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PoStreamWriterTest's fields, set by setUp().
var (
	poWriter *gettext.PoStreamWriter
	poFile   string
	// quota is vfsStream::setQuota(): the bytes the stream may still take; -1 is unlimited.
	quota int
)

// emptyHeader stands in for the prophesized PoHeader whose __toString() returns ”.
type emptyHeader struct{}

func (emptyHeader) String() string { return "" }

// fakeItem stands in for a prophesized PoItem.
type fakeItem string

func (i fakeItem) String() string { return string(i) }

// quotaFile is a file that accepts only quota bytes, as vfsStream's quota does: the rest of
// a write is dropped and the write reports the short count.
type quotaFile struct{ f *os.File }

func (q quotaFile) Write(p []byte) (int, error) {
	if quota >= 0 && len(p) > quota {
		n, err := q.f.Write(p[:quota])
		quota -= n
		if err == nil {
			err = io.ErrShortWrite
		}
		return n, err
	}
	n, err := q.f.Write(p)
	if quota >= 0 {
		quota -= n
	}
	return n, err
}

func (q quotaFile) Close() error { return q.f.Close() }

// PoStreamWriterTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $poHeader = $this->prophesize(PoHeader::class);
//	  $poHeader->__toString()->willReturn('');
//	  $this->poWriter = new PoStreamWriter();
//	  $this->poWriter->setHeader($poHeader->reveal());
//
//	  $root = vfsStream::setup();
//	  $this->poFile = new vfsStreamFile('poWriter.po');
//	  $root->addChild($this->poFile);
//	}
func PoStreamWriterTest_setUp(t *testing.T) {
	// adapt: vfsStream -> t.TempDir(); its quota -> the writer's Create hook.
	poWriter = &gettext.PoStreamWriter{Header: emptyHeader{}}
	poWriter.Create = func(uri string) (io.WriteCloser, error) {
		f, err := os.Create(uri)
		if err != nil {
			return nil, err
		}
		return quotaFile{f}, nil
	}
	quota = -1
	poFile = filepath.Join(t.TempDir(), "poWriter.po")
	assert.NoError(t, os.WriteFile(poFile, nil, 0o644))
}

// PoStreamWriterTest_testGetUriException ports:
//
//	public function testGetUriException(): void {
//	  $this->expectException(\Exception::class);
//	  $this->expectExceptionMessage('No URI set.');
//
//	  $this->poWriter->getURI();
//	}
func PoStreamWriterTest_testGetUriException(t *testing.T) {
	_, err := poWriter.URI()
	assert.ErrorContains(t, err, "No URI set.")
}

// PoStreamWriterTest_testWriteItem ports:
//
//	#[DataProvider('providerWriteData')]
//	public function testWriteItem($poContent, $expected, $long): void {
//	  if ($long) {
//	    $this->expectException(\Exception::class);
//	    $this->expectExceptionMessage('Unable to write data:');
//	  }
//
//	  // Limit the file system quota to make the write fail on long strings.
//	  vfsStream::setQuota(10);
//
//	  $this->poWriter->setURI($this->poFile->url());
//	  $this->poWriter->open();
//
//	  $poItem = $this->prophesize(PoItem::class);
//	  $poItem->__toString()->willReturn($poContent);
//
//	  $this->poWriter->writeItem($poItem->reveal());
//	  $this->poWriter->close();
//	  $this->assertEquals(file_get_contents($this->poFile->url()), $expected);
//	}
func PoStreamWriterTest_testWriteItem(t *testing.T, a testkit.Args) {
	poContent, expected, long := a.Str(0), a.Str(1), a.Bool(2)
	// Limit the file system quota to make the write fail on long strings.
	quota = 10
	poWriter.SetURI(poFile)
	assert.NoError(t, poWriter.Open())
	err := poWriter.WriteItem(fakeItem(poContent))
	if long {
		assert.ErrorContains(t, err, "Unable to write data:")
		return
	}
	assert.NoError(t, err)
	assert.NoError(t, poWriter.Close())
	contents, err := os.ReadFile(poFile)
	assert.NoError(t, err)
	assert.Equal(t, string(contents), expected)
}

// PoStreamWriterTest_testCloseException ports:
//
//	public function testCloseException(): void {
//	  $this->expectException(\Exception::class);
//	  $this->expectExceptionMessage('Cannot close stream that is not open.');
//
//	  $this->poWriter->close();
//	}
func PoStreamWriterTest_testCloseException(t *testing.T) {
	err := poWriter.Close()
	assert.ErrorContains(t, err, "Cannot close stream that is not open.")
}
