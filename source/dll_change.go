package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

// The plan captures the exact files shown before final confirmation.
type dllChangePlan struct {
	source, target         string
	sourceData, targetData []byte
	sourceInfo, targetInfo os.FileInfo
}

func prepareDLLChange(selected string, restore bool) (*dllChangePlan, error) {
	a, b, err := dllPair(selected)
	if err != nil {
		return nil, err
	}
	if restore {
		a, b = b, a
	}
	if err := checkDLLPath(a); err != nil {
		return nil, err
	}
	if err := isWindowsBinary(a); err != nil {
		return nil, err
	}
	p := &dllChangePlan{source: a, target: b}
	p.sourceData, p.sourceInfo, err = readRestoreFile(a)
	if err != nil {
		return nil, err
	}
	if _, err = os.Lstat(b); os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	if err := checkDLLPath(b); err != nil {
		return nil, err
	}
	p.targetData, p.targetInfo, err = readRestoreFile(b)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func checkDLLSnapshot(path string, info os.FileInfo, data []byte) error {
	if err := checkDLLPath(path); err != nil {
		return err
	}
	current, currentInfo, err := readRestoreFile(path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, currentInfo) || !bytes.Equal(current, data) {
		return errors.New("DLL 文件在确认后发生变化，请重新选择并确认；未执行覆盖")
	}
	return nil
}

func applyDLLChange(p *dllChangePlan, allowOverwrite bool) (string, error) {
	if p == nil {
		return "", errors.New("缺少 DLL 操作确认信息")
	}
	if err := checkDLLSnapshot(p.source, p.sourceInfo, p.sourceData); err != nil {
		return "", err
	}
	if err := isWindowsBinary(p.source); err != nil {
		return "", err
	}
	if p.targetInfo == nil {
		if err := renameNoReplace(p.source, p.target); err != nil {
			return "", fmt.Errorf("重命名 DLL 失败：%w", err)
		}
		return p.target, nil
	}
	if !allowOverwrite {
		return "", errors.New("目标文件已存在，请确认后覆盖")
	}
	if err := checkDLLSnapshot(p.target, p.targetInfo, p.targetData); err != nil {
		return "", err
	}
	if err := os.Rename(p.source, p.target); err != nil {
		return "", fmt.Errorf("覆盖 DLL 失败：%w", err)
	}
	return p.target, nil
}
