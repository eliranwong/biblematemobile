import Foundation
import Capacitor
import Mobilecore

@objc(BibleMateCorePlugin)
public class BibleMateCorePlugin: CAPPlugin, CAPBridgedPlugin {
    public let identifier = "BibleMateCorePlugin"
    public let jsName = "BibleMateCore"
    public let pluginMethods: [CAPPluginMethod] = [
        CAPPluginMethod(name: "startServer", returnType: CAPPluginReturnPromise),
        CAPPluginMethod(name: "getServerUrl", returnType: CAPPluginReturnPromise),
        CAPPluginMethod(name: "getPendingDeepLink", returnType: CAPPluginReturnPromise)
    ]

    private static var serverUrl: String = ""
    private static var resolvedDataDir: String = ""

    private func resolveBaseDir() -> String {
        let docs = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first!
        let biblemateDir = docs.appendingPathComponent("biblemate", isDirectory: true)
        if !FileManager.default.fileExists(atPath: biblemateDir.path) {
            try? FileManager.default.createDirectory(at: biblemateDir, withIntermediateDirectories: true)
        }
        return biblemateDir.path
    }

    @objc func startServer(_ call: CAPPluginCall) {
        if BibleMateCorePlugin.serverUrl.isEmpty {
            let baseDir = resolveBaseDir()
            var err: NSError?
            let url = MobilecoreStartServer(baseDir, &err)
            if let err = err {
                call.reject("Failed to start BibleMate Go core: \(err.localizedDescription)", nil, err)
                return
            }
            BibleMateCorePlugin.resolvedDataDir = baseDir
            BibleMateCorePlugin.serverUrl = url
        }
        call.resolve([
            "url": BibleMateCorePlugin.serverUrl,
            "dataDir": BibleMateCorePlugin.resolvedDataDir
        ])
    }

    @objc func getServerUrl(_ call: CAPPluginCall) {
        call.resolve(["url": BibleMateCorePlugin.serverUrl])
    }

    @objc func getPendingDeepLink(_ call: CAPPluginCall) {
        call.resolve([:])
    }
}
