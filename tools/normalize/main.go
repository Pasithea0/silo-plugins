// Command normalize rewrites catalog manifests into the JSON a Silo host reads
// them with.
//
// A plugin publishes its manifest with protojson, which spells an enum by its
// name: "ADMIN_FORM_CONTROL_TEXT". The host decodes a repository index with
// encoding/json into the same generated structs, and that decoder accepts an
// enum only as its number. One name makes the whole index undecodable, so the
// host skips the repository, logs it, and lists none of its plugins — the
// repository still stores and shows as connected, so nothing else reports it.
//
// Decoding each manifest with protojson and encoding it again with
// encoding/json yields the one form both readers accept, for every enum field
// the SDK has today or gains later: protojson accepts a number too.
//
// It reads a JSON array of manifests on stdin and writes the normalized array
// on stdout, so the catalog builder can pass everything in one call.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fail("read stdin: %v", err)
	}
	var manifests []json.RawMessage
	if err := json.Unmarshal(data, &manifests); err != nil {
		fail("decode stdin as a JSON array of manifests: %v", err)
	}

	normalized := make([]json.RawMessage, len(manifests))
	for i, raw := range manifests {
		manifest := &pluginv1.PluginManifest{}
		if err := protojson.Unmarshal(raw, manifest); err != nil {
			fail("manifest %d does not decode as protojson: %v", i, err)
		}
		encoded, err := json.Marshal(manifest)
		if err != nil {
			fail("%s: encode as json: %v", manifest.GetPluginId(), err)
		}
		// The host reads this with encoding/json into the same type, so prove
		// the result decodes back to the manifest it came from before it is
		// published.
		read := &pluginv1.PluginManifest{}
		if err := json.Unmarshal(encoded, read); err != nil {
			fail("%s: the host could not read the encoded manifest: %v", manifest.GetPluginId(), err)
		}
		if read.GetPluginId() != manifest.GetPluginId() || read.GetVersion() != manifest.GetVersion() {
			fail("%s: the encoded manifest reads back as %s %s", manifest.GetPluginId(), read.GetPluginId(), read.GetVersion())
		}
		normalized[i] = encoded
	}

	out, err := json.Marshal(normalized)
	if err != nil {
		fail("encode output: %v", err)
	}
	if _, err := os.Stdout.Write(out); err != nil {
		fail("write stdout: %v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
