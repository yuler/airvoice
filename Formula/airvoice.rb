class Airvoice < Formula
  desc "Voice-to-text CLI for Airvoice"
  homepage "https://github.com/yuler/airvoice"
  version "0.5.3"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.3/airvoice-cli-darwin-arm64"
      sha256 "ae1f7ed7c7d0c5ed7fb84e9e510cbe4fa3af8113f6338fddb7975cb99a73dbf3"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.3/airvoice-cli-darwin-amd64"
      sha256 "0b947be3f82a56e7d2d68755be4cde6dab5419e7c3e9d5119e134f455a8c8eef"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/yuler/airvoice/releases/download/v0.5.3/airvoice-cli-linux-arm64"
      sha256 "ca2934044fdf014971c0d77baafb0fabbf269192c3087855927edbe40c7d6468"
    else
      url "https://github.com/yuler/airvoice/releases/download/v0.5.3/airvoice-cli-linux-amd64"
      sha256 "4d0c2acd38350ab607c9c98b1fe572fafa33581730088c5bbec5a242d5d806a1"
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
