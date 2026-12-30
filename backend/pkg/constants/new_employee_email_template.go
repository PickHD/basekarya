package constants

const NewEmployeeEmailTemplate = emailTop + `      <h1>Selamat Datang di Basekarya!</h1>
      <p>Akun karyawan Anda sudah siap digunakan.</p>
    </div>
    <div class="body">
      <h2>Halo {{.Name}},</h2>
      <p>Akun karyawan Anda telah dibuat. Berikut kredensial login Anda:</p>
      <div class="info-box">
        <table>
          <tr><td>Username</td><td>{{.Username}}</td></tr>
          <tr><td>Password</td><td>{{.Password}}</td></tr>
        </table>
      </div>
      <p style="color: #dc2626;"><strong>Penting: Segera ubah password Anda setelah login pertama.</strong></p>
      <p>Terima kasih,<br/><strong>HR Team</strong></p>` + emailBottom
