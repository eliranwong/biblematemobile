import UIKit
import Capacitor

class BibleMateViewController: CAPBridgeViewController {
    override open func capacitorDidLoad() {
        bridge?.registerPluginInstance(BibleMateCorePlugin())
    }
}
