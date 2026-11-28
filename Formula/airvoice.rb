class Airvoice < Formula
  desc "Voice-to-text CLI for Airvoice"
  homepage "https://github.com/yuler/airvoice"
  version "0.5.4"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.4/airvoice-cli-darwin-arm64"
      sha256 "5402749e107bbdd1f8335ba4d3e0cf5415c84bdab2dde95761796d1404e5ce2b"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.4/airvoice-cli-darwin-amd64"
      sha256 "c98985c006a9973e65ff759dff576f9bf6a566a14eaadf3190fecdebfc0cbac3"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.4/airvoice-cli-linux-arm64"
      sha256 "f921e9788d7c8285f4238907ad349c26a048b4357f2525bc20b88725d6d9089f"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.4/airvoice-cli-linux-amd64"
      sha256 "c6cf5c5665cc8a3959ff57a11f126ba8705ac1ae3833136e6b12718dd4b83327"
    end
  end

  def install
    if OS.mac?
      binary = Hardware::CPU.arm? ? "airvoice-cli-darwin-arm64" : "airvoice-cli-darwin-amd64"
    else
      binary = Hardware::CPU.arm? ? "airvoice-cli-linux-arm64" : "airvoice-cli-linux-amd64"
    end
    bin.install binary => "airvoice"
  end

  test do
    assert_match "airvoice", shell_output("#{bin}/airvoice version")
  end
end
