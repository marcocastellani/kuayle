import fs from 'node:fs'
let h=fs.readFileSync('dist/index.html','utf8')
let data=file=>fs.readFileSync('dist/'+file,'utf8')
let script=h.match(/<script [^>]+src="([^"]+)"[^>]*><\/script>/)
h=h.replace(script[0],'').replace(/<link [^>]+href="([^"]+\.css)"[^>]*>/,(_,path)=>'<style>'+data(path)+'</style>').replace('</body>',()=>'<script type="module">'+data(script[1]).replaceAll('</script','<\\/script')+'</script></body>')
fs.writeFileSync('Kuayle-Dashboard.html',h)
