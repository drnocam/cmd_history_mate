package repository

import (
	"context"
	"database/sql"
	"log"
	"strings"

	"cmd-history-mate/internal/domain"
)

// SeedData represents a command with its description and categories
type SeedData struct {
	Cmd        string
	Desc       string
	Categories []string
}

// GetSeedCommands returns the list of seed commands
func GetSeedCommands() []SeedData {
	return []SeedData{
		{`find . -type f -name "*.log" -mtime +7 -delete`, "Find and delete .log files older than 7 days", []string{"find", "cleanup", "system-admin"}},
		{`grep -r "error" /var/log/ --include="*.log"`, `Search for "error" in all log files under /var/log`, []string{"grep", "search", "logs"}},
		{`ps aux | grep -v grep | grep nginx`, "List Nginx processes (excluding grep process)", []string{"ps", "process", "grep"}},
		{`du -sh * | sort -hr | head -10`, "Sort and show the 10 largest files/directories", []string{"du", "disk-usage", "sort"}},
		{`awk '{print $1}' access.log | sort | uniq -c | sort -nr`, "Count and sort IP addresses from log file", []string{"awk", "text-processing", "logs"}},
		{`sed -i 's/old/new/g' file.txt`, `Replace all "old" words with "new" in file`, []string{"sed", "text-edit", "replace"}},
		{`cat file.txt | tr '[:lower:]' '[:upper:]'`, "Convert all letters in file to uppercase", []string{"cat", "tr", "text-transform"}},
		{`tar -czvf backup.tar.gz /path/to/directory`, "Backup directory as compressed tar archive", []string{"tar", "backup", "compression"}},
		{`rsync -avz --progress source/ user@remote:/destination/`, "Sync files to remote server", []string{"rsync", "sync", "backup"}},
		{`ssh -i ~/.ssh/key.pem user@host -p 2222`, "Connect with private SSH key and custom port", []string{"ssh", "remote", "security"}},
		{`ffmpeg -i input.mp4 -c:v libx264 -crf 23 -c:a aac output.mp4`, "Convert video to H.264 format", []string{"ffmpeg", "video", "encoding", "convert"}},
		{`ffmpeg -i video.mp4 -ss 00:01:00 -t 00:00:30 -c copy clip.mp4`, "Extract 30-second clip starting from 1st minute", []string{"ffmpeg", "video", "cut", "trim"}},
		{`docker ps -a --format "table {{.ID}}\t{{.Names}}\t{{.Status}}"`, "Show Docker containers in formatted table", []string{"docker", "container", "monitoring"}},
		{`docker-compose up -d --build`, "Start Docker Compose services in background with rebuild", []string{"docker", "docker-compose", "deployment"}},
		{`podman run -d --name nginx -p 80:80 nginx:alpine`, "Run Nginx container with Podman", []string{"podman", "container", "web-server"}},
		{`journalctl -f -u nginx.service`, "Follow Nginx service logs", []string{"systemd", "logs", "monitoring"}},
		{`systemctl list-units --type=service --state=failed`, "List failed services", []string{"systemd", "service", "troubleshooting"}},
		{`lsof -i :8080`, "Show processes using port 8080", []string{"network", "ports", "troubleshooting"}},
		{`netstat -tulpn | grep :80`, "Show services listening on port 80", []string{"network", "ports", "monitoring"}},
		{`mysql -u root -p database_name < backup.sql`, "Restore MySQL database from SQL dump file", []string{"mysql", "database", "restore", "backup"}},
		{`mysqldump -u root -p --single-transaction database_name > backup.sql`, "Backup MySQL database with transaction safety", []string{"mysql", "database", "dump", "backup"}},
		{`pg_dump -U postgres -h localhost database_name > backup.sql`, "Backup PostgreSQL database", []string{"postgresql", "database", "dump", "backup"}},
		{`psql -U postgres -h localhost database_name < backup.sql`, "Restore PostgreSQL database", []string{"postgresql", "database", "restore", "backup"}},
		{`cat largefile.log | grep "ERROR" | head -100`, "Find first 100 errors in large log file", []string{"pipe", "grep", "logs", "filter"}},
		{`tail -f /var/log/syslog | grep -E "(error|fail|critical)"`, "Live track error messages in syslog", []string{"tail", "grep", "logs", "monitoring"}},
		{`find /var/www -type f -name "*.php" -exec grep -l "mysql_connect" {} \;`, "Search for old mysql functions in PHP files", []string{"find", "grep", "security", "audit"}},
		{`chmod -R 755 /var/www/html`, "Set web directory permissions recursively", []string{"permissions", "web-server", "security"}},
		{`chown -R www-data:www-data /var/www/html`, "Change web directory ownership recursively", []string{"ownership", "web-server", "security"}},
		{`df -hT | grep -v tmpfs`, "Show disk usage excluding tmpfs", []string{"disk", "storage", "monitoring"}},
		{`free -mh`, "Show memory usage in MB/GB format", []string{"memory", "monitoring", "system-info"}},
		{`uptime`, "Show system uptime and load average", []string{"system-info", "monitoring"}},
		{`who -b`, "Show last system boot time", []string{"system-info", "boot", "security"}},
		{`last -n 10`, "Show last 10 login records", []string{"security", "audit", "login"}},
		{`crontab -l`, "List current user's cron jobs", []string{"cron", "scheduling", "automation"}},
		{`(crontab -l 2>/dev/null; echo "0 2 * * * /path/to/backup.sh") | crontab -`, "Add cron job (preserving existing ones)", []string{"cron", "scheduling", "automation"}},
		{`ip a show eth0`, "Show network information for eth0 interface", []string{"network", "ip", "interface"}},
		{`ss -tuln`, "Show all listening sockets", []string{"network", "sockets", "monitoring"}},
		{`wget -c https://example.com/largefile.zip`, "Continue interrupted download", []string{"download", "wget", "network"}},
		{`curl -s https://api.github.com/users/username | jq '.public_repos'`, "Fetch data from JSON API and parse with jq", []string{"curl", "api", "json", "web"}},
		{`scp -r /local/dir user@remote:/remote/dir`, "Copy directory recursively to remote server", []string{"scp", "copy", "remote", "backup"}},
		{`watch -n 2 'df -h | grep /dev/sda1'`, "Check disk usage every 2 seconds", []string{"monitoring", "watch", "disk"}},
		{`alias ll='ls -la --color=auto'`, "Create shortcut for ls -la", []string{"alias", "productivity", "shell"}},
		{`history | awk '{print $2}' | sort | uniq -c | sort -nr | head -10`, "Show top 10 most used commands", []string{"history", "awk", "productivity"}},
		{`tmux new -s mysession`, "Start new tmux session", []string{"tmux", "terminal", "productivity"}},
		{`screen -S mysession -d -m command_to_run`, "Run command in screen session", []string{"screen", "terminal", "background"}},
		{`kill -9 $(lsof -t -i:3000)`, "Kill process using port 3000", []string{"kill", "process", "network"}},
		{`pkill -f "python app.py"`, "Kill process by specific string", []string{"pkill", "process", "management"}},
		{`renice -n 10 -p $(pidof mysql)`, "Change MySQL process priority", []string{"renice", "process", "priority"}},
		{`strace -p $(pidof nginx) 2>&1 | head -20`, "Trace system calls of Nginx process", []string{"strace", "debugging", "process"}},
		{`ls -la | grep "^d"`, "List only directories", []string{"ls", "grep", "filter"}},
		{`cat file.csv | cut -d',' -f1,3`, "Extract 1st and 3rd columns from CSV file", []string{"cat", "cut", "csv", "text-processing"}},
		{`sort file.txt | uniq -u`, "Show unique lines that don't repeat", []string{"sort", "uniq", "text-processing"}},
		{`tee output.txt`, "Write to both screen and file", []string{"tee", "output", "redirection"}},
		{`xargs -I {} echo "Processing {}" < files.txt`, "Run command for each line in file", []string{"xargs", "automation", "batch"}},
		{`find . -type f -name "*.jpg" -exec convert {} -resize 800x600 {} \;`, "Resize all JPG images", []string{"find", "imagemagick", "batch", "image"}},
		{`convert image.jpg -quality 80% image_compressed.jpg`, "Compress JPEG by reducing quality", []string{"imagemagick", "image", "compress"}},
		{`ffmpeg -f concat -i filelist.txt -c copy output.mp4`, "Merge multiple videos", []string{"ffmpeg", "video", "merge", "concat"}},
		{`ffmpeg -i input.mkv -map 0 -c copy output.mp4`, "Convert MKV to MP4 without changing codec", []string{"ffmpeg", "video", "container", "convert"}},
		{`ffmpeg -i audio.mp3 -c:a libopus -b:a 64k audio.opus`, "Convert MP3 to Opus format", []string{"ffmpeg", "audio", "encoding", "convert"}},
		{`docker exec -it container_name /bin/bash`, "Enter running container with interactive shell", []string{"docker", "container", "debug"}},
		{`docker logs --tail 50 -f container_name`, "Follow last 50 lines of container logs", []string{"docker", "logs", "monitoring"}},
		{`docker system prune -a -f`, "Clean all unused Docker resources", []string{"docker", "cleanup", "maintenance"}},
		{`podman generate systemd --name container_name --files`, "Create systemd service from Podman container", []string{"podman", "systemd", "container"}},
		{`mysql -e "SHOW PROCESSLIST;" -u root -p`, "Show MySQL process list from command line", []string{"mysql", "database", "monitoring"}},
		{`pg_ctl -D /var/lib/postgresql/data restart`, "Restart PostgreSQL service", []string{"postgresql", "database", "service"}},
		{`redis-cli INFO memory | grep used_memory_human`, "Show Redis memory usage", []string{"redis", "database", "monitoring"}},
		{`mongo --eval "db.stats()" database_name`, "Show MongoDB database statistics", []string{"mongodb", "database", "monitoring"}},
		{`ssh-copy-id user@remote_host`, "Copy SSH key to remote server", []string{"ssh", "security", "automation"}},
		{`rsync --dry-run -av source/ destination/`, "Run rsync in test mode (no changes)", []string{"rsync", "backup", "test"}},
		{`tar -tf archive.tar.gz`, "List contents of tar archive (without extracting)", []string{"tar", "archive", "inspection"}},
		{`gpg -c secret.txt`, "Encrypt file with GPG", []string{"gpg", "encryption", "security"}},
		{`openssl rand -base64 32`, "Generate random 32-character base64 password", []string{"openssl", "security", "password"}},
		{`diff -u file1.txt file2.txt`, "Show differences between two files", []string{"diff", "comparison", "text"}},
		{`patch -p1 < changes.patch`, "Apply patch file", []string{"patch", "update", "maintenance"}},
		{`vmstat 1 10`, "Show system statistics every 1 second for 10 times", []string{"vmstat", "monitoring", "performance"}},
		{`iostat -x 2`, "Show disk I/O statistics every 2 seconds", []string{"iostat", "disk", "performance"}},
		{`mpstat -P ALL 2`, "Show all CPU statistics every 2 seconds", []string{"mpstat", "cpu", "performance"}},
		{`sar -u 1 3`, "Show CPU usage every 1 second for 3 times", []string{"sar", "monitoring", "performance"}},
		{`tcpdump -i eth0 -n port 80`, "Listen to traffic on port 80 via eth0", []string{"tcpdump", "network", "security"}},
		{`nmap -sV -p 22,80,443 target_host`, "Scan service versions on target", []string{"nmap", "security", "network"}},
		{`htop -u www-data`, "Show only processes of www-data user", []string{"htop", "process", "monitoring"}},
		{`lsblk -o NAME,SIZE,FSTYPE,MOUNTPOINT`, "Show block devices in formatted way", []string{"lsblk", "disk", "storage"}},
		{`blkid /dev/sda1`, "Show UUID and type of disk partition", []string{"blkid", "disk", "filesystem"}},
		{`mount -t nfs server:/share /mnt/nfs`, "Mount NFS share", []string{"mount", "nfs", "network-storage"}},
		{`umount -l /mnt/busy`, "Lazy unmount of busy directory", []string{"umount", "filesystem"}},
		{`dd if=/dev/zero of=/swapfile bs=1M count=2048`, "Create 2GB swap file", []string{"dd", "swap", "memory"}},
		{`mkswap /swapfile && swapon /swapfile`, "Create and activate swap file", []string{"swap", "memory", "system"}},
		{`ln -s /path/to/original /path/to/link`, "Create symbolic link", []string{"ln", "links", "filesystem"}},
		{`readlink -f /usr/bin/python`, "Show target of symbolic link", []string{"readlink", "links", "inspection"}},
		{`updatedb`, "Update locate database", []string{"updatedb", "search", "maintenance"}},
		{`whereis python3`, "Find python3 binary, source and man pages", []string{"whereis", "search", "binaries"}},
		{`which -a python`, "Show paths of all python binaries", []string{"which", "search", "binaries"}},
		{`env | grep -i proxy`, "Search for proxy settings in environment variables", []string{"env", "environment", "proxy"}},
		{`export PATH=$PATH:/new/path`, "Add new path to PATH", []string{"export", "environment", "path"}},
		{`uname -a`, "Show all system information", []string{"uname", "system-info", "kernel"}},
		{`lsmod | grep nvidia`, "Search for nvidia in loaded kernel modules", []string{"lsmod", "kernel", "drivers"}},
		{`modprobe vboxdrv`, "Load kernel module", []string{"modprobe", "kernel", "drivers"}},
	}
}

func Seed(ctx context.Context, db *sql.DB) error {
	// Check if data exists
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM commands").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil // Already seeded
	}

	return SeedForce(ctx, db)
}

// SeedForce seeds the database, ignoring existing data checks
func SeedForce(ctx context.Context, db *sql.DB) error {
	log.Println("Seeding database...")

	tagRepo := NewTagRepository(db)
	cmdRepo := NewCommandRepository(db)

	// Get or create tags from seed data
	tagMap := make(map[string]int64)

	seeds := GetSeedCommands()

	// Collect all unique tags
	allTags := make(map[string]bool)
	for _, s := range seeds {
		for _, t := range s.Categories {
			allTags[t] = true
		}
	}

	// Create tags
	for tagName := range allTags {
		// Check if tag exists
		existingTag, err := tagRepo.GetByName(ctx, tagName)
		if err == nil && existingTag != nil {
			tagMap[tagName] = existingTag.ID
			continue
		}
		tag := &domain.Tag{Name: tagName}
		if err := tagRepo.Create(ctx, tag); err != nil {
			// Ignore duplicate errors
			if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return err
			}
			existingTag, _ = tagRepo.GetByName(ctx, tagName)
			if existingTag != nil {
				tagMap[tagName] = existingTag.ID
			}
			continue
		}
		tagMap[tagName] = tag.ID
	}

	// Create commands
	for _, s := range seeds {
		cmd := &domain.Command{
			CmdText:     s.Cmd,
			Description: s.Desc,
		}
		if err := cmdRepo.Create(ctx, cmd); err != nil {
			return err
		}
		for _, t := range s.Categories {
			if tagID, ok := tagMap[t]; ok {
				if err := cmdRepo.AddTag(ctx, cmd.ID, tagID); err != nil {
					// Ignore duplicate tag errors
					continue
				}
			}
		}
	}

	log.Println("Seeding completed.")
	return nil
}

// ResetDatabase clears all data from the database
func ResetDatabase(ctx context.Context, db *sql.DB) error {
	log.Println("Resetting database...")

	tables := []string{"command_tags", "commands", "tags", "categories", "bookmarks"}
	for _, table := range tables {
		_, err := db.ExecContext(ctx, "DELETE FROM "+table)
		if err != nil {
			return err
		}
	}

	log.Println("Database reset completed.")
	return nil
}
