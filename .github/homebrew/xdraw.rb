cask "xdraw" do
  version "@VERSION@"
  sha256 "@SHA256@"

  url "https://github.com/vinaycharlie01/xdraw-go/releases/download/v#{version}/xdraw-#{version}.dmg"
  name "Xdraw"
  desc "Whiteboard with a hand-drawn style"
  homepage "https://github.com/vinaycharlie01/xdraw-go"

  depends_on macos: :ventura

  app "Xdraw.app"

  caveats <<~EOS
    Xdraw is not notarized by Apple yet, so macOS blocks it the first time.
    Open it once, then choose "Open Anyway" in
    System Settings > Privacy & Security.
  EOS
end
