"""Source contract tests use only temporary synthetic copies; no Docker/network."""
import importlib.util,pathlib,tempfile,shutil,unittest
HERE=pathlib.Path(__file__).parent;ROOT=HERE.parent
spec=importlib.util.spec_from_file_location('wings_source_contract',HERE/'verify-source.py');M=importlib.util.module_from_spec(spec);spec.loader.exec_module(M)
class Contract(unittest.TestCase):
    def fixture(self):
        temp=tempfile.TemporaryDirectory();root=pathlib.Path(temp.name)/'source';shutil.copytree(ROOT,root,ignore=shutil.ignore_patterns('.git','__pycache__'));self.addCleanup(temp.cleanup);return root
    def test_actual_source_has_current_upstream_and_all_five_deployed_patches(self):self.assertEqual(M.verify()['historicalDmsPatches'],5)
    def test_lost_patch_dependency_or_toolchain_refuses(self):
        for path in ['dms/patches/0005-dms-v2-unsupported-oom.patch','go.mod','go.sum']:
            root=self.fixture();p=root/path;p.write_bytes(p.read_bytes()+b'\n')
            with self.assertRaises(RuntimeError):M.verify(root)
    def test_stale_version_publication_workflow_and_upstream_docker_change_refuse(self):
        for path,raw in [('VERSION',b'1.13.5-dms.3\n'),('.github/workflows/publish.yml',b'name: forbidden\n'),('Dockerfile',b'FROM unreviewed:latest\n')]:
            root=self.fixture();p=root/path;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(raw)
            with self.assertRaises(RuntimeError):M.verify(root)
    def test_unlisted_go_file_or_changed_security_runtime_refuses(self):
        for path in ['new-unreviewed.go','router/tokens/transfer.go','environment/docker/resources.go']:
            root=self.fixture();p=root/path;p.write_bytes(p.read_bytes()+b'\n'if p.exists()else b'package main\n')
            with self.assertRaises(RuntimeError):M.verify(root)
    def test_lfs_pointer_instead_of_the_real_zip_fixture_refuses(self):
        root=self.fixture();(root/'server/filesystem/testdata/test.zip').write_bytes(b'version https://git-lfs.github.com/spec/v1\n')
        with self.assertRaises(RuntimeError):M.verify(root)
if __name__=='__main__':unittest.main()
