package main

import "github.com/egoist/mygo"

// dialogOpenFolder shows the native folder chooser; call it from a goroutine.
func dialogOpenFolder(parent *mygo.Window) ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    parent,
		Title:     "选择要导入的文件夹",
		Directory: true,
	})
}
