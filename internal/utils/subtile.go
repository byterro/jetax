package utils

import (
	"io"
	"os"
	"path/filepath"
)

// 负责在刮削的过程中在字幕文件夹里面查找是否有字幕文件，如果有的话就返回字幕文件的路径
// 字幕文件的格式应该是 ID.srt

func FindSubtitleFile(movieID string, subtitleFolder string) (string, error) {
	subtitleFile := movieID + ".srt"
	subtitlePath := filepath.Join(subtitleFolder, subtitleFile)

	// 检查字幕文件是否存在
	if _, err := os.Stat(subtitlePath); err == nil {
		return subtitlePath, nil // 返回字幕文件的路径
	} else if os.IsNotExist(err) {
		return "", nil // 字幕文件不存在
	} else {
		return "", err // 其他错误
	}
}

// 如果文件存在，根据给定的新路径复制字幕文件
func CopySubtitleFile(subtitlePath string, newFolderPath string) error {
	if subtitlePath == "" {
		return nil // 如果没有字幕文件，直接返回
	}
	// 修改字幕文件名为 movieID.zh.srt
	baseName := filepath.Base(subtitlePath)
	ext := filepath.Ext(baseName)
	nameWithoutExt := baseName[:len(baseName)-len(ext)]
	newFileName := nameWithoutExt + ".zh" + ext

	// 构建新的字幕文件路径
	newSubtitlePath := filepath.Join(newFolderPath, newFileName)

	// 复制字幕文件到新的路径
	inputFile, err := os.Open(subtitlePath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	outputFile, err := os.Create(newSubtitlePath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, inputFile)
	return err
}
