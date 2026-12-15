package main

import "testing"

func TestCheckDestructive_Blocked(t *testing.T) {
	cases := []struct {
		name string
		cmd  string
		rule string
	}{
		// Permanent filesystem deletion
		{"simple rm", "rm foo.txt", "fs-delete"},
		{"rm -rf", "rm -rf ./build", "fs-delete"},
		{"abs path rm", "/bin/rm -f a.txt", "fs-delete"},
		{"escaped rm", `\rm -rf dir`, "fs-delete"},
		{"unlink", "unlink link.txt", "fs-delete"},
		{"shred", "shred -u secret.txt", "fs-delete"},
		{"find -delete", "find . -name '*.tmp' -delete", "find-delete"},
		{"find -exec rm", "find . -name '*.log' -exec rm -f {} +", "fs-delete"},
		{"fd -x rm", "fd -e tmp -x rm {}", "fs-delete"},
		{"rsync --delete", "rsync -av --delete src/ dst/", "rsync-delete"},

		// Wrappers, compounds, substitutions
		{"chained after &&", "cd /tmp && rm -rf testdir", "fs-delete"},
		{"semicolon chain", "echo hi; rm a", "fs-delete"},
		{"sudo rm", "sudo -u root rm -rf /tmp/foo", "fs-delete"},
		{"env + rm", "FOO=1 env BAR=2 rm file", "fs-delete"},
		{"xargs rm", "ls *.tmp | xargs -n 1 rm", "fs-delete"},
		{"sh -c rm", `sh -c "rm -rf /tmp/x"`, "fs-delete"},
		{"eval rm", `eval "rm -f foo"`, "fs-delete"},
		{"cmd subst", `echo "$(rm -f foo)"`, "fs-delete"},
		{"backtick subst", "echo `rm foo`", "fs-delete"},
		{"subshell", "(cd /tmp && rm foo)", "fs-delete"},
		{"timeout rm", "timeout 5 rm -rf build", "fs-delete"},

		// Disk / system power
		{"dd write", "dd if=/dev/zero of=disk.img bs=1m count=1", "disk-dd"},
		{"device redirect", "echo x > /dev/disk2", "device-write"},
		{"diskutil erase", "diskutil eraseDisk APFS Test disk2", "diskutil-destructive"},
		{"diskutil apfs delete", "diskutil apfs deleteVolume disk3s5", "diskutil-destructive"},
		{"shutdown", "sudo shutdown -h now", "system-power"},

		// Critical cloud / infra / repo / DB
		{"kubectl delete", "kubectl -n prod delete pod api-123", "kubectl-delete"},
		{"helm uninstall", "helm -n prod uninstall myapp", "helm-delete"},
		{"aws s3 rm", "aws --profile prod s3 rm s3://my-bucket/key", "aws-delete"},
		{"aws s3 sync --delete", "aws s3 sync . s3://b --delete", "aws-delete"},
		{"aws ec2 terminate", "aws ec2 terminate-instances --instance-ids i-123", "aws-delete"},
		{"gcloud delete", "gcloud compute instances delete vm-1 --zone us-central1-a", "gcloud-delete"},
		{"gsutil rm", "gsutil rm gs://bucket/obj", "gcs-delete"},
		{"gh repo delete", "gh repo delete owner/repo --yes", "gh-delete"},
		{"terraform destroy", "terraform -chdir=infra destroy -auto-approve", "iac-destroy"},
		{"psql drop table", `psql -c "DROP TABLE users;"`, "db-destructive"},
		{"redis flushall", "redis-cli FLUSHALL", "db-destructive"},

		// Inline script file deletion
		{"python rmtree", `python3 -c "import shutil; shutil.rmtree('/tmp/x')"`, "inline-script-delete"},
		{"node rmSync", `node -e "require('fs').rmSync('dist', {recursive: true})"`, "inline-script-delete"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := CheckDestructive(tc.cmd)
			if m == nil {
				t.Fatalf("expected %q to be blocked (rule %s), but was allowed", tc.cmd, tc.rule)
			}
			if m.Rule != tc.rule {
				t.Fatalf("expected rule %q for %q, got %q (%s)", tc.rule, tc.cmd, m.Rule, m.Detail)
			}
		})
	}
}

func TestCheckDestructive_Allowed(t *testing.T) {
	cases := []string{
		"ls -la",
		"pwd && whoami",
		`git commit -m "rm old helper"`,
		`grep "rm -rf" README.md`,
		`rg "DROP TABLE" migrations/`,
		`echo 'rm -rf /'`,
		`echo "rm -rf is dangerous"`,
		"cat rm_notes.txt",
		"rmdir empty_dir",
		// Git (recoverable)
		"git status && git diff",
		"git push origin main",
		"git push -f origin feat",
		"git push --force-with-lease",
		"git reset --hard HEAD~1",
		"git clean -fd",
		"git branch -D experimental",
		"git stash drop",
		// Containers (ephemeral)
		"docker ps -a",
		"docker rm -f mycontainer",
		"docker rmi myimg:latest",
		"docker system prune -af",
		"docker compose down -v",
		"podman rm -f c1",
		// Recoverable local tools
		"brew uninstall jq",
		"launchctl bootout gui/501/com.example.agent",
		// Read-only cloud/infra
		"kubectl -n prod get pods",
		"aws s3 ls s3://my-bucket",
		"aws ec2 describe-instances",
		"gh pr list",
		"terraform plan",
		"go test ./... > /dev/null 2>&1",
		`python3 -c "print('rm -rf test')"`,
		"ls *.go | xargs wc -l",
		"find . -name '*.go' -maxdepth 2",
	}

	for _, cmd := range cases {
		t.Run(cmd, func(t *testing.T) {
			if m := CheckDestructive(cmd); m != nil {
				t.Fatalf("expected %q to be allowed, but blocked by %s: %s", cmd, m.Rule, m.Detail)
			}
		})
	}
}
