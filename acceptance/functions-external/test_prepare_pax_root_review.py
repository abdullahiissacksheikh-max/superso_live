"""Independent inert-metadata/provenance and raw-header regression cases."""
import gzip
import unittest
import test_prepare as f
p=f.p
class PaxRootReview(unittest.TestCase):
    def test_different_timestamp_bytes_change_archive_identity_not_member_data(self):
        first=f.with_pax(f.pax_record(b'-123.0'))
        second=f.with_pax(f.pax_record(b'+456.000001'))
        a,b=p.archive(first,'flutter'),p.archive(second,'flutter')
        self.assertEqual(a.files,b.files)
        self.assertNotEqual(p.sha(a.data),p.sha(b.data))
        self.assertEqual(a.data,first)
        self.assertFalse(any('PaxHeader' in name for name in a.files))
    def test_prefix_does_not_admit_following_link_member(self):
        raw=gzip.decompress(f.flutter([('lib/unsafe',b'',f.tarfile.SYMTYPE)]))
        blob=gzip.compress(f.pax_block(f.pax_record())+raw,mtime=0)
        with self.assertRaises(p.SafetyError):p.archive(blob,'flutter')
    def test_following_raw_member_checksum_still_mandatory(self):
        prefix=f.pax_block(f.pax_record())
        raw=bytearray(gzip.decompress(f.flutter()));raw[0]^=1
        with self.assertRaisesRegex(p.SafetyError,'TAR_HEADER'):
            p.archive(gzip.compress(prefix+raw,mtime=0),'flutter')
