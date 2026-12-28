// pptxgenjs leaves Office's palette in the theme. This puts Rubix's colours there, so the
// slides' colours are theme colours and can all be changed in one place in PowerPoint.
const fs = require("fs")
const JSZip = require(require.resolve("jszip", { paths: [require.resolve("pptxgenjs")] }))

exports.applyTheme = async (file, { name, colors }) => {
  const zip = await JSZip.loadAsync(fs.readFileSync(file))
  for (const part of Object.keys(zip.files).filter((f) => /^ppt\/theme\/theme\d+\.xml$/.test(f))) {
    const scheme = Object.entries(colors).map(([k, v]) => `<a:${k}><a:srgbClr val="${v}"/></a:${k}>`).join("")
    const xml = await zip.file(part).async("string")
    zip.file(part, xml.replace(/<a:clrScheme[\s\S]*?<\/a:clrScheme>/, `<a:clrScheme name="${name}">${scheme}</a:clrScheme>`).replace(/(<a:theme [^>]*?name=")[^"]*/, `$1${name}`))
  }
  // Folder entries in the zip stop some cloud services opening the file.
  for (const f of Object.keys(zip.files)) if (zip.files[f].dir) delete zip.files[f]
  fs.writeFileSync(file, await zip.generateAsync({ type: "nodebuffer", compression: "DEFLATE" }))
}
