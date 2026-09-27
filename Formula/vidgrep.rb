class Vidgrep < Formula
    git_url = "https://github.com/mschilli/homebrew"
    url git_url, :using => :git
    version "0.0.1"
    desc "Pick videos from animated thumbnails"
    head git_url, :using => :git
    homepage "https://github.com/mschilli"

    depends_on "go" => :build

    def install
      ENV['GOPATH'] = buildpath
      cd "projects/vidgrep" do
          system "go", "build"
          bin.install "vidgrep"
      end
    end
end
