package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

var logfile string = "log.txt"

var replList = []string{
	"HEYDOUGA-", "HEYDOUGA", "CARIBBEANCOM", "CARIB", "1PONDO", "1PON", "PACOMA", "PACO", "10MUSUME", "-10MU",
	"TOKYO-HOT", "(S1)", "[THZU.CC]", "「麻豆」", "(", ")", ".PRT", "MP4-KTR", "[rarbg]", "WEBDL-", "_HD_",
	"-hd-", "-vr-", "-lr-", "-hd.", "-vr.", "-lr.", "x2160x", "x1080x", "[x2160p]", "[x1080p]", ".HEVC", "_FULL",
	"FULL.", "x264 AAC", "x265 AAC", "x264_aac", "x265_aac", "-h264-", "-h265-", "-h264.", "-h265.", ".x264",
	".x265", " X264", " X265", "[x264]", "[x265]", "H.264", "H.265", "DVDRIP", "DVD ", ".XXX.", ".4k.", "-4k.",
	"-4k-", "2160P", "1440P", "1080P", "960P", "720P", "540P", "480P", "360P", "4096x2160", "1920x1080",
	"1280x720", "960x720", "640x480", "4096×2160", "1920×1080", "1280×720", "960×720", "640×480", "90fps",
	"60fps", "30fps", ".cht", ".chs",
}

func removeEscapeString(filename string) string {
	filename = strings.ToUpper(filename)
	for _, s := range replList {
		filename = strings.ReplaceAll(filename, strings.ToUpper(s), "")
	}
	return filename
}

func getFileNumber(filePath string) string {
	realName := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	filename := strings.ToUpper(realName)
	filename = strings.ReplaceAll(filename, "-C.", ".")
	filename = strings.ReplaceAll(filename, ".PART", "-CD")
	filename = strings.ReplaceAll(filename, "-PART", "-CD")
	filename = strings.ReplaceAll(filename, " EP.", ".EP")
	filename = strings.ReplaceAll(filename, "-CD-", "")

	filename = removeEscapeString(filename)
	oumeiFilename := strings.ReplaceAll(filename, " ", "-")

	// 去除时间
	re1 := regexp.MustCompile(`\d{4}[-_.]\d{1,2}[-_.]\d{1,2}`)
	filename = re1.ReplaceAllString(filename, "")
	re2 := regexp.MustCompile(`[ \[]\d{2}[-_.]\d{2}[-_.]\d{2}\]?`)
	filename = re2.ReplaceAllString(filename, "")
	filename = strings.ReplaceAll(filename, " ", "-")

	// 去除分集
	re3 := regexp.MustCompile(`-CD\d{1,2}`)
	filename = re3.ReplaceAllString(filename, "")
	re4 := regexp.MustCompile(`[-_ .][A-Z0-9]{1}$`)
	filename = re4.ReplaceAllString(filename, "")

	// 转换番号
	filename = strings.ReplaceAll(filename, "FC2-PPV", "FC2-")
	filename = strings.ReplaceAll(filename, "FC2PPV", "FC2-")
	filename = strings.ReplaceAll(filename, "--", "-")
	filename = strings.ReplaceAll(filename, "GACHIPPV", "GACHI")

	// 提取番号
	if strings.Contains(filename, "MYWIFE") && regexp.MustCompile(`NO\.\d*`).MatchString(filename) {
		re := regexp.MustCompile(`NO\.(\d*)`)
		m := re.FindStringSubmatch(filename)
		if len(m) > 1 {
			return fmt.Sprintf("Mywife No.%s", m[1])
		}
	}
	if m := regexp.MustCompile(`CW3D2D?BD-?\d{2,}`).FindString(filename); m != "" {
		return strings.ToUpper(m)
	}
	if m := regexp.MustCompile(`MMR-?[A-Z]{2,}-?\d+[A-Z]*`).FindString(filename); m != "" {
		return strings.ReplaceAll(strings.ToUpper(m), "MMR-", "MMR")
	}
	if m := regexp.MustCompile(`([A-Z0-9-]{2,})[-_\.]{1}2?0?(\d{2}[-\.]\d{2}[-\.]\d{2})`).FindStringSubmatch(oumeiFilename); len(m) > 2 {
		return strings.Title(strings.Trim(m[1], "-") + "." + strings.ReplaceAll(m[2], "-", "."))
	}
	if m := regexp.MustCompile(`XXX-AV-\d{4,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`MKY-[A-Z]+-\d{3,}`).FindString(filename); m != "" {
		return m
	}
	if strings.Contains(filename, "FC2") {
		filename = strings.ReplaceAll(filename, "PPV", "")
		filename = strings.ReplaceAll(filename, "_", "-")
		filename = strings.ReplaceAll(filename, "--", "-")
		if m := regexp.MustCompile(`FC2-\d{5,}`).FindString(filename); m != "" {
			return m
		}
		if m := regexp.MustCompile(`FC2\d{5,}`).FindString(filename); m != "" {
			return strings.ReplaceAll(m, "FC2", "FC2-")
		}
		return filename
	}
	if strings.Contains(filename, "HEYZO") {
		filename = strings.ReplaceAll(filename, "_", "-")
		filename = strings.ReplaceAll(filename, "--", "-")
		if m := regexp.MustCompile(`HEYZO-\d{3,}`).FindString(filename); m != "" {
			return m
		}
		if m := regexp.MustCompile(`HEYZO\d{3,}`).FindString(filename); m != "" {
			return strings.ReplaceAll(m, "HEYZO", "HEYZO-")
		}
		return filename
	}
	if m := regexp.MustCompile(`(H4610|C0930|H0930)-[A-Z]+\d{4,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`KIN8(TENGOKU)?-?\d{3,}`).FindString(filename); m != "" {
		return strings.ReplaceAll(strings.ReplaceAll(m, "TENGOKU", "-"), "--", "-")
	}
	if m := regexp.MustCompile(`S2M[BD]*-\d{3,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`MCB3D[BD]*-\d{2,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`T28-\d{3,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`TH101-\d{3,}-\d{5,}`).FindString(filename); m != "" {
		return strings.ToLower(m)
	}
	if m := regexp.MustCompile(`([A-Z]{2,})00(\d{3})`).FindStringSubmatch(filename); len(m) > 2 {
		return m[1] + "-" + m[2]
	}
	if m := regexp.MustCompile(`\d{2,}[A-Z]{2,}-\d{2,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`[A-Z]{2,}-\d{2,}[Z]*`).FindString(filename); m != "" {
		surenDic := map[string]string{
			"SHN-": "116", "GANA": "200", "CUTE-": "229", "LUXU": "259", "ARA-": "261", "DCV-": "277",
			"EWDX": "299", "MAAN": "300", "MIUM": "300", "NTK-": "300", "KIRAY-": "314", "KJO-": "326",
			"EVA-": "326", "NAMA-": "332", "KNB-": "336", "SIMM-": "345", "NTR-": "348", "JAC-": "390",
			"KIWVR": "408", "INST": "413", "SRYA": "417", "SUKE-": "428", "MFC-": "435", "HHH-": "451",
			"TEN-": "459", "MLA-": "476", "SGK-": "483", "GCB-": "485", "SEI-": "502", "STCV": "529",
			"MY-": "292",
		}
		for k, v := range surenDic {
			if strings.Contains(m, k) {
				return v + m
			}
		}
		return m
	}
	if m := regexp.MustCompile(`[A-Z]+-[A-Z]\d+`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`\d{2,}[-_]\d{2,}`).FindString(filename); m != "" {
		return m
	}
	if m := regexp.MustCompile(`\d{3,}-[A-Z]{3,}`).FindString(filename); m != "" {
		return regexp.MustCompile(`\d+-[A-Z]+`).FindString(m)
	}
	if m := regexp.MustCompile(`^N\d{4}\D*$`).FindString(filename); m != "" {
		return strings.ToLower(regexp.MustCompile(`N\d{4}`).FindString(m))
	}
	if m := regexp.MustCompile(`\W+N\d{4}\D*$`).FindString(filename); m != "" {
		return strings.ToLower(regexp.MustCompile(`N\d{4}`).FindString(m))
	}
	if m := regexp.MustCompile(`([A-Z]{2,}).*?(\d{3,})`).FindStringSubmatch(filename); len(m) > 2 {
		return m[1] + "-" + m[2]
	}
	// fallback
	tempName := regexp.MustCompile(`[【(（\[].+?[\]）)】]`).ReplaceAllString(realName, "")
	tempName = strings.Trim(tempName, " @")
	// 忽略NFC转换和日文编码
	return tempName
}

// ConvertSrtFromFolders 遍历根文件夹，处理每个子文件夹中的srt文件
func ConvertSrtFromFolders(rootFolder, targetFolder, logFile string) error {
	if _, err := os.Stat(targetFolder); os.IsNotExist(err) {
		if err := os.MkdirAll(targetFolder, 0755); err != nil {
			return fmt.Errorf("创建目标文件夹失败: %w", err)
		}
	}

	logF, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("创建日志文件失败: %w", err)
	}
	defer logF.Close()
	writer := bufio.NewWriter(logF)
	defer writer.Flush()

	processedCount := 0
	errorCount := 0

	// 遍历根文件夹下的所有子文件夹
	entries, err := os.ReadDir(rootFolder)
	if err != nil {
		return fmt.Errorf("读取根文件夹失败: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		subFolderPath := filepath.Join(rootFolder, entry.Name())
		fmt.Printf("处理文件夹: %s\n", entry.Name())

		// 在子文件夹中查找srt文件
		srtFiles, err := findSrtFiles(subFolderPath)
		if err != nil {
			fmt.Printf("警告: 处理文件夹 %s 时出错: %v\n", entry.Name(), err)
			errorCount++
			continue
		}

		if len(srtFiles) == 0 {
			fmt.Printf("警告: 文件夹 %s 中未找到srt文件\n", entry.Name())
			fmt.Fprintf(writer, "未找到srt文件: %s\n", entry.Name())
			continue
		}

		// 处理找到的srt文件
		for _, srtFile := range srtFiles {
			// 使用文件夹名称来生成新的文件名
			fileNumber := getFileNumber(entry.Name())
			if fileNumber == "" {
				fileNumber = entry.Name()
			}

			fileExt := filepath.Ext(srtFile)
			newName := fileNumber + fileExt
			newFilePath := filepath.Join(targetFolder, newName)

			// 如果目标文件已存在，添加序号
			counter := 1
			originalNewName := newName
			for {
				if _, err := os.Stat(newFilePath); os.IsNotExist(err) {
					break
				}
				newName = fmt.Sprintf("%s_%d%s", strings.TrimSuffix(originalNewName, fileExt), counter, fileExt)
				newFilePath = filepath.Join(targetFolder, newName)
				counter++
			}

			// 移动文件
			err := moveFile(srtFile, newFilePath)
			if err != nil {
				fmt.Printf("错误: 移动文件失败 %s -> %s: %v\n", srtFile, newFilePath, err)
				fmt.Fprintf(writer, "移动失败: %s -> %s (错误: %v)\n", filepath.Base(srtFile), newName, err)
				errorCount++
				continue
			}

			fmt.Fprintf(writer, "%s <- %s (来源文件夹: %s)\n", newName, filepath.Base(srtFile), entry.Name())
			fmt.Printf("  %s -> %s\n", filepath.Base(srtFile), newName)
			processedCount++
		}
	}

	fmt.Printf("\n=== 处理完成 ===\n")
	fmt.Printf("成功处理: %d 个文件\n", processedCount)
	fmt.Printf("错误数量: %d\n", errorCount)
	return nil
}

// findSrtFiles 在指定文件夹中查找所有srt文件
func findSrtFiles(folderPath string) ([]string, error) {
	var srtFiles []string

	err := filepath.Walk(folderPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.ToLower(filepath.Ext(info.Name())) == ".srt" {
			srtFiles = append(srtFiles, path)
		}
		return nil
	})

	return srtFiles, err
}

// ConvertSrt 原有的功能保持不变
func ConvertSrt(oldSrtFolder, newSrtFolder, logFile string) error {
	if _, err := os.Stat(newSrtFolder); os.IsNotExist(err) {
		if err := os.MkdirAll(newSrtFolder, 0755); err != nil {
			return err
		}
	}
	logF, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer logF.Close()
	writer := bufio.NewWriter(logF)
	defer writer.Flush()

	err = filepath.Walk(oldSrtFolder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.Contains(info.Name(), ".png") {
			return nil
		}
		fileNumber := getFileNumber(info.Name())
		fileExt := filepath.Ext(info.Name())
		newName := fileNumber + fileExt
		newFile := filepath.Join(newSrtFolder, newName)
		moveFile(path, newFile)
		writer.WriteString(fmt.Sprintf("%s <- %s\n", newName, info.Name()))
		fmt.Println(newName, info.Name())
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Println("done!!!!")
	return nil
}

// MoveFile 移动文件，支持覆盖目标文件
func moveFile(src, dst string) error {
	// 尝试直接重命名
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}
	// 检查是否需要处理目标文件存在的情况
	if errors.Is(err, syscall.EEXIST) || errors.Is(err, os.ErrExist) {
		// 删除已存在的目标文件
		if err := os.Remove(dst); err != nil {
			return fmt.Errorf("无法删除目标文件: %w", err)
		}
		// 重试重命名
		return os.Rename(src, dst)
	}
	return err
}

// 如果存在直接覆盖
func copyFile(src, dst string) error {
	input, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open source failed: %w", err)
	}
	defer input.Close()

	output, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("create destination failed: %w", err)
	}
	defer output.Close()

	// 直接复制（无需显式Seek）
	_, err = io.Copy(output, input)
	if err != nil {
		return fmt.Errorf("copy operation failed: %w", err)
	}

	output.Sync()
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法:")
		fmt.Println("  模式1 (原有功能): go run subt.go <文件夹路径>")
		fmt.Println("  模式2 (新功能): go run subt.go -folders <根文件夹路径> <目标文件夹路径>")
		os.Exit(1)
	}

	// 新功能: 处理多个子文件夹中的srt文件
	if len(os.Args) >= 4 && os.Args[1] == "-folders" {
		rootFolder := os.Args[2]
		targetFolder := os.Args[3]

		fmt.Printf("遍历文件夹: %s\n", rootFolder)
		fmt.Printf("目标文件夹: %s\n", targetFolder)

		err := ConvertSrtFromFolders(rootFolder, targetFolder, logfile)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 原有功能保持不变
	folderPath := os.Args[1]
	oldSrtFolder := fmt.Sprintf("%s/%s", folderPath, "temp")
	newSrtFolder := fmt.Sprintf("%s/%s", folderPath, "subx")
	err := ConvertSrt(oldSrtFolder, newSrtFolder, logfile)
	if err != nil {
		fmt.Println(err)
		return
	}
}
