class Airvoice < Formula
  desc "Voice-to-text CLI for Airvoice"
  homepage "https://github.com/yuler/airvoice"
  version "0.5.5"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.5/airvoice-cli-darwin-arm64"
      sha256 "d0789ae81f816de6ef686a349c6ee29d186ff1b4436e5f74645fc3c4bc2c90cb"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.5/airvoice-cli-darwin-amd64"
      sha256 "95ec0f0c3eab439905456c4477025aed2635f2b3556927cf142f68578cbefc24"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.5/airvoice-cli-linux-arm64"
      sha256 "6b99de29f88f52adee4966ab31fb72db08ff3b71c1d505f08347e7165927ea36"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.5/airvoice-cli-linux-amd64"
      sha256 "b500df21470b4fae93a7cb1ee9b9e1dd9fc19daf8fdc9d4886c91b07ce9afb7c"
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
