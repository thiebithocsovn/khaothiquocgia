// Trang chủ duy nhất là khaothiso.vercel.app. Bản trên GitHub chuyển sang đó, giữ nguyên phần sau của link để link đã gửi trước đây vẫn chạy.
// Em đang làm bài dở ở địa chỉ cũ thì ở lại: bài chưa gửi còn nằm trong trình duyệt theo đúng địa chỉ đó.
if (/\.github\.io$/.test(location.hostname)) {
  let dangThi = false;
  try { dangThi = !!JSON.parse(localStorage.getItem('ktqg.bai'))?.phien; } catch { /* không có bài dở */ }
  if (!dangThi) location.replace('https://khaothiso.vercel.app' + location.pathname.replace(/^\/khaothiquocgia/, '') + location.search + location.hash);
}
