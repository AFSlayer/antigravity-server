package patches

// renderFileUpload238 rewrites the 2.38 media handler. 2.38 checks the number of attachments where a batch of files
// comes in, and hands the files that fit to the handler for each file, whose callback does not list the count among
// what it reads. So the batch is partitioned with the count and the limit, which it reads, before the bundle looks at
// it; the handler for each file asks only about the file, as the count reaches the helper as the hook runs; and the
// size checks and the video branch stream a file over the limit to the workspace, as before.
//
// Groups 4 to 10 of fileUploadLargeFileStreamingRe: the hook's head, the names of its count and limit, what lies up to
// the try of the handler for each file, the name of that file, the handler's body up to the batch, and the name of the
// batch.
func renderFileUpload238(g [][]byte) string {
	count, limit, file, batch := string(g[5]), string(g[6]), string(g[8]), string(g[10])
	handled := func(f string) string {
		return `(!window.__agyHandledFiles||!window.__agyHandledFiles.has(` + f + `))&&(!window.__agyIsFileHandled||!window.__agyIsFileHandled(` + f + `))`
	}
	body := fileUploadVideoBranchRe.ReplaceAllStringFunc(string(g[9]), func(m string) string {
		sub := fileUploadVideoBranchRe.FindStringSubmatch(m)
		return `else if(` + sub[1] + `.includes(` + sub[2] + `.type.toLowerCase()))` + sub[3] + `if(` + sub[2] + `.size>20971520){if(window.__agyUpload){if(` + handled(sub[2]) + `)window.__agyUpload([` + sub[2] + `]);return;}}else try{`
	})
	body = fileUploadSizeLimitBranchRe.ReplaceAllString(body, `if($1.size>$2){if(window.__agyUpload){if((!window.__agyHandledFiles||!window.__agyHandledFiles.has($1))&&(!window.__agyIsFileHandled||!window.__agyIsFileHandled($1)))window.__agyUpload([$1]);return;}}`)
	return string(g[4]) + `window.__agySyncMediaState&&window.__agySyncMediaState(` + count + `,` + limit + `);` +
		string(g[7]) + `if(window.__agyShouldStreamSingle&&window.__agyShouldStreamSingle(` + file + `)){if(window.__agyUpload){if(` + handled(file) + `)window.__agyUpload([` + file + `]);return;}}` +
		body + batch + `=window.__agyPartitionFiles?window.__agyPartitionFiles(` + batch + `,` + limit + `-` + count + `,` + count + `):Array.from(` + batch + `).filter(_f=>` + handled("_f") + `);if(` + batch + `.length!==0){`
}
