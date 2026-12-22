# Rendered from packaging/homebrew in samuelb/cassetty for each release: edit it there.
class Cassetty < Formula
  desc "Cassette deck music player for the terminal"
  homepage "https://cassetty.io"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "https://github.com/samuelb/cassetty/releases/download/vREPLACE_WITH_VERSION/cassetty_darwin_arm64.tar.gz"
      sha256 "REPLACE_WITH_DARWIN_ARM64_SHA256"
    end
    on_intel do
      url "https://github.com/samuelb/cassetty/releases/download/vREPLACE_WITH_VERSION/cassetty_darwin_amd64.tar.gz"
      sha256 "REPLACE_WITH_DARWIN_AMD64_SHA256"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/samuelb/cassetty/releases/download/vREPLACE_WITH_VERSION/cassetty_linux_arm64.tar.gz"
      sha256 "REPLACE_WITH_LINUX_ARM64_SHA256"
    end
    on_intel do
      url "https://github.com/samuelb/cassetty/releases/download/vREPLACE_WITH_VERSION/cassetty_linux_amd64.tar.gz"
      sha256 "REPLACE_WITH_LINUX_AMD64_SHA256"
    end
  end

  def install
    bin.install "cassetty"
    # Homebrew keeps README, LICENSE and NOTICE by itself, but not this one.
    prefix.install "THIRD_PARTY_LICENSES"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/cassetty -version")
  end
end
