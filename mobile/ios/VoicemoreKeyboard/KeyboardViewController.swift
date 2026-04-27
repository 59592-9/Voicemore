import UIKit
import AVFoundation

class KeyboardViewController: UIInputViewController {

    // MARK: - Constants
    private let appGroupID = "group.com.voicemore.app"
    private let serverUrlKey = "server_url"
    private let defaultServerUrl = "http://192.168.1.100:8080"
    private let apiPath = "/api/v1/recognize"
    private let sampleRate: Double = 16000

    // MARK: - State
    private enum State { case idle, recording, processing, done }
    private var currentState: State = .idle

    // MARK: - Audio
    private var audioEngine: AVAudioEngine?
    private var pcmBuffer = Data()

    // MARK: - UI
    private var containerView: UIView!
    private var cardView: UIView!
    private var hintLabel: UILabel!
    private var statusLabel: UILabel!
    private var resultLabel: UILabel!
    private var resultCard: UIView!
    private var micButton: UIButton!
    private var waveformView: WaveformView!
    private var closeButton: UIButton!
    private var nextKeyboardButton: UIButton!

    // MARK: - Lifecycle

    override func viewDidLoad() {
        super.viewDidLoad()
        setupUI()
    }

    override func viewWillAppear(_ animated: Bool) {
        super.viewWillAppear(animated)
    }

    // MARK: - UI Setup

    private func setupUI() {
        view.backgroundColor = UIColor(red: 0.94, green: 0.95, blue: 0.96, alpha: 1.0)

        // Card
        cardView = UIView()
        cardView.backgroundColor = .white
        cardView.layer.cornerRadius = 20
        cardView.layer.shadowColor = UIColor.black.cgColor
        cardView.layer.shadowOpacity = 0.12
        cardView.layer.shadowOffset = CGSize(width: 0, height: 4)
        cardView.layer.shadowRadius = 16
        cardView.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(cardView)

        NSLayoutConstraint.activate([
            cardView.centerXAnchor.constraint(equalTo: view.centerXAnchor),
            cardView.centerYAnchor.constraint(equalTo: view.centerYAnchor),
            cardView.widthAnchor.constraint(equalToConstant: 260),
        ])

        let stack = UIStackView()
        stack.axis = .vertical
        stack.alignment = .center
        stack.spacing = 8
        stack.translatesAutoresizingMaskIntoConstraints = false
        cardView.addSubview(stack)

        NSLayoutConstraint.activate([
            stack.topAnchor.constraint(equalTo: cardView.topAnchor, constant: 16),
            stack.bottomAnchor.constraint(equalTo: cardView.bottomAnchor, constant: -16),
            stack.leadingAnchor.constraint(equalTo: cardView.leadingAnchor, constant: 16),
            stack.trailingAnchor.constraint(equalTo: cardView.trailingAnchor, constant: -16),
        ])

        // Title bar
        let titleBar = makeTitleBar()
        stack.addArrangedSubview(titleBar)
        titleBar.widthAnchor.constraint(equalTo: stack.widthAnchor).isActive = true

        // Hint label
        hintLabel = UILabel()
        hintLabel.text = "按住 说话"
        hintLabel.font = UIFont.systemFont(ofSize: 15, weight: .medium)
        hintLabel.textColor = UIColor(white: 0.07, alpha: 1)
        hintLabel.textAlignment = .center
        stack.addArrangedSubview(hintLabel)

        // Status label
        statusLabel = UILabel()
        statusLabel.text = ""
        statusLabel.font = UIFont.systemFont(ofSize: 10, weight: .semibold)
        statusLabel.textColor = UIColor(white: 0.56, alpha: 1)
        statusLabel.textAlignment = .center
        stack.addArrangedSubview(statusLabel)

        // Result card (hidden initially)
        resultCard = UIView()
        resultCard.backgroundColor = UIColor(red: 0.97, green: 0.98, blue: 0.98, alpha: 1)
        resultCard.layer.cornerRadius = 12
        resultCard.isHidden = true
        resultCard.translatesAutoresizingMaskIntoConstraints = false

        resultLabel = UILabel()
        resultLabel.font = UIFont.systemFont(ofSize: 13)
        resultLabel.textColor = UIColor(white: 0.07, alpha: 1)
        resultLabel.numberOfLines = 2
        resultLabel.translatesAutoresizingMaskIntoConstraints = false
        resultCard.addSubview(resultLabel)
        NSLayoutConstraint.activate([
            resultLabel.topAnchor.constraint(equalTo: resultCard.topAnchor, constant: 10),
            resultLabel.bottomAnchor.constraint(equalTo: resultCard.bottomAnchor, constant: -10),
            resultLabel.leadingAnchor.constraint(equalTo: resultCard.leadingAnchor, constant: 12),
            resultLabel.trailingAnchor.constraint(equalTo: resultCard.trailingAnchor, constant: -12),
        ])
        stack.addArrangedSubview(resultCard)
        resultCard.widthAnchor.constraint(equalTo: stack.widthAnchor).isActive = true

        // Mic button container (for waveform overlay)
        let btnContainer = UIView()
        btnContainer.translatesAutoresizingMaskIntoConstraints = false
        btnContainer.widthAnchor.constraint(equalToConstant: 64).isActive = true
        btnContainer.heightAnchor.constraint(equalToConstant: 64).isActive = true

        micButton = UIButton(type: .custom)
        micButton.backgroundColor = .black
        micButton.layer.cornerRadius = 32
        micButton.layer.shadowColor = UIColor.black.cgColor
        micButton.layer.shadowOpacity = 0.18
        micButton.layer.shadowOffset = CGSize(width: 0, height: 6)
        micButton.layer.shadowRadius = 12
        micButton.setImage(UIImage(systemName: "mic.fill"), for: .normal)
        micButton.tintColor = .white
        micButton.translatesAutoresizingMaskIntoConstraints = false
        btnContainer.addSubview(micButton)
        NSLayoutConstraint.activate([
            micButton.topAnchor.constraint(equalTo: btnContainer.topAnchor),
            micButton.bottomAnchor.constraint(equalTo: btnContainer.bottomAnchor),
            micButton.leadingAnchor.constraint(equalTo: btnContainer.leadingAnchor),
            micButton.trailingAnchor.constraint(equalTo: btnContainer.trailingAnchor),
        ])

        waveformView = WaveformView()
        waveformView.translatesAutoresizingMaskIntoConstraints = false
        waveformView.isHidden = true
        waveformView.isUserInteractionEnabled = false
        btnContainer.addSubview(waveformView)
        NSLayoutConstraint.activate([
            waveformView.centerXAnchor.constraint(equalTo: btnContainer.centerXAnchor),
            waveformView.centerYAnchor.constraint(equalTo: btnContainer.centerYAnchor),
            waveformView.widthAnchor.constraint(equalToConstant: 48),
            waveformView.heightAnchor.constraint(equalToConstant: 28),
        ])

        stack.addArrangedSubview(btnContainer)

        // Next keyboard button
        nextKeyboardButton = UIButton(type: .system)
        nextKeyboardButton.setTitle("🌐", for: .normal)
        nextKeyboardButton.addTarget(self, action: #selector(handleInputModeList(from:with:)), for: .allTouchEvents)
        stack.addArrangedSubview(nextKeyboardButton)

        // Touch events for mic button
        micButton.addTarget(self, action: #selector(micTouchDown), for: .touchDown)
        micButton.addTarget(self, action: #selector(micTouchUp), for: [.touchUpInside, .touchUpOutside, .touchCancel])
    }

    private func makeTitleBar() -> UIView {
        let bar = UIView()
        bar.translatesAutoresizingMaskIntoConstraints = false
        bar.heightAnchor.constraint(equalToConstant: 32).isActive = true

        let logo = UILabel()
        logo.text = "voicemore"
        logo.font = UIFont.systemFont(ofSize: 13, weight: .semibold)
        logo.textColor = UIColor(white: 0.2, alpha: 1)
        logo.translatesAutoresizingMaskIntoConstraints = false
        bar.addSubview(logo)

        closeButton = UIButton(type: .system)
        closeButton.setImage(UIImage(systemName: "xmark"), for: .normal)
        closeButton.tintColor = UIColor(white: 0.56, alpha: 1)
        closeButton.translatesAutoresizingMaskIntoConstraints = false
        closeButton.addTarget(self, action: #selector(dismissKeyboard), for: .touchUpInside)
        bar.addSubview(closeButton)

        NSLayoutConstraint.activate([
            logo.leadingAnchor.constraint(equalTo: bar.leadingAnchor),
            logo.centerYAnchor.constraint(equalTo: bar.centerYAnchor),
            closeButton.trailingAnchor.constraint(equalTo: bar.trailingAnchor),
            closeButton.centerYAnchor.constraint(equalTo: bar.centerYAnchor),
            closeButton.widthAnchor.constraint(equalToConstant: 28),
            closeButton.heightAnchor.constraint(equalToConstant: 28),
        ])

        return bar
    }

    // MARK: - Actions

    @objc private func dismissKeyboard() {
        dismissKeyboard()
    }

    @objc private func micTouchDown() {
        guard currentState == .idle else { return }
        startRecording()
    }

    @objc private func micTouchUp() {
        guard currentState == .recording else { return }
        stopRecording()
    }

    // MARK: - Recording

    private func startRecording() {
        currentState = .recording
        pcmBuffer = Data()

        setUIState(.recording)

        let session = AVAudioSession.sharedInstance()
        try? session.setCategory(.record, mode: .measurement, options: [])
        try? session.setActive(true)

        audioEngine = AVAudioEngine()
        guard let engine = audioEngine else { return }

        let inputNode = engine.inputNode
        let format = AVAudioFormat(commonFormat: .pcmFormatInt16,
                                   sampleRate: sampleRate,
                                   channels: 1,
                                   interleaved: true)!

        inputNode.installTap(onBus: 0, bufferSize: 4096, format: format) { [weak self] buffer, _ in
            guard let self = self else { return }
            if let channelData = buffer.int16ChannelData {
                let frameLength = Int(buffer.frameLength)
                let data = Data(bytes: channelData[0], count: frameLength * 2)
                self.pcmBuffer.append(data)
                DispatchQueue.main.async {
                    self.waveformView.update()
                }
            }
        }

        try? engine.start()
    }

    private func stopRecording() {
        currentState = .processing
        setUIState(.processing)

        audioEngine?.inputNode.removeTap(onBus: 0)
        audioEngine?.stop()
        audioEngine = nil
        try? AVAudioSession.sharedInstance().setActive(false)

        let pcmData = pcmBuffer
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            guard let self = self else { return }
            let wavData = self.pcmToWav(pcm: pcmData, sampleRate: Int(self.sampleRate), channels: 1, bitsPerSample: 16)
            self.sendToServer(wavData: wavData) { result in
                DispatchQueue.main.async {
                    if let text = result, !text.isEmpty {
                        self.textDocumentProxy.insertText(text)
                        self.setUIState(.done, text: text)
                        DispatchQueue.main.asyncAfter(deadline: .now() + 2) {
                            self.setUIState(.idle)
                        }
                    } else {
                        self.setUIState(.idle)
                    }
                }
            }
        }
    }

    // MARK: - UI State

    private func setUIState(_ state: State, text: String = "") {
        currentState = state
        switch state {
        case .idle:
            hintLabel.text = "按住 说话"
            statusLabel.text = ""
            resultCard.isHidden = true
            micButton.setImage(UIImage(systemName: "mic.fill"), for: .normal)
            waveformView.isHidden = true
            waveformView.stopAnimating()
        case .recording:
            hintLabel.text = "松开 停止"
            statusLabel.text = "LISTENING..."
            resultCard.isHidden = true
            micButton.setImage(nil, for: .normal)
            waveformView.isHidden = false
            waveformView.startAnimating()
        case .processing:
            hintLabel.text = "处理中..."
            statusLabel.text = "PROCESSING"
            resultCard.isHidden = true
            micButton.setImage(UIImage(systemName: "arrow.triangle.2.circlepath"), for: .normal)
            waveformView.isHidden = true
            waveformView.stopAnimating()
        case .done:
            hintLabel.text = "完成"
            statusLabel.text = "AUTO-FORMATTED"
            if !text.isEmpty {
                resultLabel.text = text
                resultCard.isHidden = false
            }
            micButton.setImage(UIImage(systemName: "checkmark"), for: .normal)
            waveformView.isHidden = true
        }
    }

    // MARK: - Network

    private func getServerUrl() -> String {
        let defaults = UserDefaults(suiteName: appGroupID)
        return defaults?.string(forKey: serverUrlKey) ?? defaultServerUrl
    }

    private func sendToServer(wavData: Data, completion: @escaping (String?) -> Void) {
        let serverUrl = getServerUrl()
        guard let url = URL(string: "\(serverUrl)\(apiPath)") else {
            completion(nil)
            return
        }

        let boundary = "VoicemoreBoundary\(Int(Date().timeIntervalSince1970))"
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue("multipart/form-data; boundary=\(boundary)", forHTTPHeaderField: "Content-Type")
        request.timeoutInterval = 30

        var body = Data()
        body.append("--\(boundary)\r\n".data(using: .utf8)!)
        body.append("Content-Disposition: form-data; name=\"audio\"; filename=\"audio.wav\"\r\n".data(using: .utf8)!)
        body.append("Content-Type: audio/wav\r\n\r\n".data(using: .utf8)!)
        body.append(wavData)
        body.append("\r\n--\(boundary)--\r\n".data(using: .utf8)!)
        request.httpBody = body

        URLSession.shared.dataTask(with: request) { data, response, _ in
            guard let data = data,
                  let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
                  let text = json["text"] as? String else {
                completion(nil)
                return
            }
            completion(text)
        }.resume()
    }

    // MARK: - WAV Encoding

    private func pcmToWav(pcm: Data, sampleRate: Int, channels: Int, bitsPerSample: Int) -> Data {
        var wav = Data()
        let dataSize = pcm.count
        let byteRate = sampleRate * channels * bitsPerSample / 8
        let blockAlign = channels * bitsPerSample / 8

        func append16LE(_ v: Int) {
            wav.append(UInt8(v & 0xFF))
            wav.append(UInt8((v >> 8) & 0xFF))
        }
        func append32LE(_ v: Int) {
            wav.append(UInt8(v & 0xFF))
            wav.append(UInt8((v >> 8) & 0xFF))
            wav.append(UInt8((v >> 16) & 0xFF))
            wav.append(UInt8((v >> 24) & 0xFF))
        }

        wav.append("RIFF".data(using: .ascii)!)
        append32LE(36 + dataSize)
        wav.append("WAVE".data(using: .ascii)!)
        wav.append("fmt ".data(using: .ascii)!)
        append32LE(16)
        append16LE(1)
        append16LE(channels)
        append32LE(sampleRate)
        append32LE(byteRate)
        append16LE(blockAlign)
        append16LE(bitsPerSample)
        wav.append("data".data(using: .ascii)!)
        append32LE(dataSize)
        wav.append(pcm)

        return wav
    }
}

// MARK: - WaveformView

class WaveformView: UIView {
    private var bars: [UIView] = []
    private var displayLink: CADisplayLink?
    private let barCount = 6

    override init(frame: CGRect) {
        super.init(frame: frame)
        backgroundColor = .clear
        setupBars()
    }

    required init?(coder: NSCoder) {
        super.init(coder: coder)
        setupBars()
    }

    private func setupBars() {
        bars.forEach { $0.removeFromSuperview() }
        bars = []
        for _ in 0..<barCount {
            let bar = UIView()
            bar.backgroundColor = .white
            bar.layer.cornerRadius = 1.5
            addSubview(bar)
            bars.append(bar)
        }
    }

    override func layoutSubviews() {
        super.layoutSubviews()
        let total = bounds.width
        let barW: CGFloat = 3
        let gap = (total - CGFloat(barCount) * barW) / CGFloat(barCount + 1)
        for (i, bar) in bars.enumerated() {
            let x = gap + CGFloat(i) * (barW + gap)
            bar.frame = CGRect(x: x, y: bounds.height / 2 - 4, width: barW, height: 8)
        }
    }

    func startAnimating() {
        displayLink = CADisplayLink(target: self, selector: #selector(tick))
        displayLink?.add(to: .main, forMode: .common)
    }

    func stopAnimating() {
        displayLink?.invalidate()
        displayLink = nil
        bars.forEach { $0.frame.size.height = 8; $0.center.y = bounds.height / 2 }
    }

    func update() {
        // called on audio data arrival for real-time feel
    }

    @objc private func tick() {
        for bar in bars {
            let h = CGFloat.random(in: 4...26)
            UIView.animate(withDuration: 0.1) {
                bar.frame = CGRect(x: bar.frame.origin.x,
                                   y: self.bounds.height / 2 - h / 2,
                                   width: bar.frame.width,
                                   height: h)
            }
        }
    }
}
