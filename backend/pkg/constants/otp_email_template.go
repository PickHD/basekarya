package constants

const OTPEmailTemplate = emailTop + `      <h1>Reset Password</h1>
      <p>Gunakan kode OTP ini untuk membuat password baru.</p>
    </div>
    <div class="body">
      <h2>Halo {{.Name}},</h2>
      <p>
        Kami menerima permintaan untuk mereset password akun Basekarya Anda.
        Masukkan kode OTP berikut untuk melanjutkan:
      </p>
      <div class="info-box">
        <table>
          <tr><td>Username</td><td>{{.Username}}</td></tr>
          <tr><td>Kode OTP</td><td style="color: #1d4ed8; font-size: 28px; letter-spacing: 6px;"><strong>{{.Code}}</strong></td></tr>
        </table>
      </div>
      <p>Kode ini berlaku selama {{.ValidMinutes}} menit dan hanya bisa dipakai sekali.</p>
      <p style="color: #dc2626;"><strong>Penting: Jangan berikan kode ini kepada siapa pun, termasuk pihak yang mengaku dari Basekarya.</strong></p>
      <p>Jika Anda tidak meminta reset password, abaikan email ini. Password Anda tidak akan berubah.</p>
      <p>Terima kasih,<br/><strong>Tim Basekarya</strong></p>` + emailBottom
