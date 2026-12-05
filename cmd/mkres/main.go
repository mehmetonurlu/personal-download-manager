// Command mkres writes a Windows .syso with manifest, icon and version info.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/akavel/rsrc/rsrc"
)

const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0" xmlns:asmv3="urn:schemas-microsoft-com:asm.v3">
  <assemblyIdentity type="win32" name="PDM.{{NAME}}" version="{{VER}}.0" processorArchitecture="amd64"/>
  <description>{{DESC}}</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
      <supportedOS Id="{1f676c76-80e1-4239-95bb-83d0f6d0da78}"/>
    </application>
  </compatibility>
  <asmv3:application>
    <asmv3:windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
      <longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware>
    </asmv3:windowsSettings>
  </asmv3:application>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
</assembly>`

func u16(s string) []byte {
	var b bytes.Buffer
	for _, r := range utf16.Encode([]rune(s)) {
		binary.Write(&b, binary.LittleEndian, r)
	}
	b.Write([]byte{0, 0})
	return b.Bytes()
}

func pad4(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// node builds one VS_VERSIONINFO style block.
func node(key string, value []byte, valueLen uint16, typ uint16, children ...[]byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0, 0}) // length placeholder
	binary.Write(&b, binary.LittleEndian, valueLen)
	binary.Write(&b, binary.LittleEndian, typ)
	b.Write(u16(key))
	pad4(&b)
	b.Write(value)
	for _, c := range children {
		pad4(&b)
		b.Write(c)
	}
	out := b.Bytes()
	binary.LittleEndian.PutUint16(out[0:], uint16(len(out)))
	return out
}

func strNode(k, v string) []byte {
	val := u16(v)
	return node(k, val, uint16(len(val)/2), 1)
}

func versionInfo(desc, product, ver, orig string) []byte {
	parts := strings.Split(ver, ".")
	n := make([]uint32, 4)
	for i := 0; i < 4 && i < len(parts); i++ {
		v, _ := strconv.Atoi(parts[i])
		n[i] = uint32(v)
	}
	ms, ls := n[0]<<16|n[1], n[2]<<16|n[3]
	var fixed bytes.Buffer
	for _, v := range []uint32{0xFEEF04BD, 0x00010000, ms, ls, ms, ls, 0x3F, 0, 0x40004, 1, 0, 0, 0} {
		binary.Write(&fixed, binary.LittleEndian, v)
	}
	table := node("041F04B0", nil, 0, 1,
		strNode("CompanyName", product),
		strNode("FileDescription", desc),
		strNode("FileVersion", ver+".0"),
		strNode("InternalName", strings.TrimSuffix(orig, ".exe")),
		strNode("LegalCopyright", "Copyright © 2026 Mehmet Onurlu. GPL-3.0"),
		strNode("OriginalFilename", orig),
		strNode("ProductName", product),
		strNode("ProductVersion", ver),
	)
	sfi := node("StringFileInfo", nil, 0, 1, table)
	var tr bytes.Buffer
	binary.Write(&tr, binary.LittleEndian, uint16(0x041F))
	binary.Write(&tr, binary.LittleEndian, uint16(0x04B0))
	vfi := node("VarFileInfo", nil, 0, 1, node("Translation", tr.Bytes(), 4, 0))
	return node("VS_VERSION_INFO", fixed.Bytes(), uint16(fixed.Len()), 0, sfi, vfi)
}

func main() {
	out := flag.String("o", "rsrc.syso", "output")
	ico := flag.String("ico", "", "icon")
	desc := flag.String("desc", "Personal Download Manager", "file description")
	name := flag.String("name", "App", "manifest name")
	ver := flag.String("ver", "1.0.0", "version")
	orig := flag.String("orig", "PDM.exe", "original file name")
	flag.Parse()
	man := strings.NewReplacer("{{NAME}}", *name, "{{VER}}", *ver, "{{DESC}}", *desc).Replace(manifest)
	mf := *out + ".manifest"
	if err := os.WriteFile(mf, []byte(man), 0o644); err != nil {
		log.Fatal(err)
	}
	defer os.Remove(mf)
	rsrc.ExtraResources = append(rsrc.ExtraResources, struct {
		Kind uint32
		ID   uint16
		Data []byte
	}{16, 1, versionInfo(*desc, "Personal Download Manager", *ver, *orig)})
	// manifest gets ID 1, icon group ID 2
	if err := rsrc.Embed(*out, "amd64", mf, *ico); err != nil {
		log.Fatal(err)
	}
}
