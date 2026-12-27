import SwiftUI

struct UsageStatsSheetView: View {
    @ObservedObject var settings: AppSettings
    @ObservedObject var statsStore: UsageStatsStore = .shared
    let theme: AppTheme

    @Environment(\.dismiss) private var dismiss

    @State private var selectedRange: Int = 0 // 0 = 7d, 1 = 30d
    @State private var showResetConfirm = false
    @State private var toastMessage: String?
    @State private var isToastError = false

    private var strings: AppStrings { settings.strings }

    var body: some View {
        let summary = statsStore.summary()

        NavigationStack {
            ZStack {
                theme.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 16) {
                        summaryCards(summary)
                        trendCard(summary)
                        hourlyCard(summary)
                        hostsCard(summary)
                        if summary.totalCount > 0 {
                            resetButton
                        }
                    }
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
                    .padding(.bottom, 28)
                }
            }
            .navigationTitle(strings.statsTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button(strings.done) {
                        dismiss()
                    }
                    .fontWeight(.semibold)
                    .foregroundStyle(theme.accent)
                }
            }
            .toast(message: $toastMessage, isError: $isToastError, theme: theme)
            .alert(strings.statsResetConfirmTitle, isPresented: $showResetConfirm) {
                Button(strings.cancel, role: .cancel) {}
                Button(strings.statsResetConfirmAction, role: .destructive) {
                    statsStore.reset()
                    isToastError = false
                    toastMessage = strings.toastStatsReset
                }
            } message: {
                Text(strings.statsResetConfirmBody)
            }
        }
    }

    private func summaryCards(_ summary: UsageStatsSummary) -> some View {
        HStack(spacing: 10) {
            metricCard(value: formatCompact(summary.totalCount), label: strings.statsTotalCount)
            metricCard(value: formatCompact(summary.totalChars), label: strings.statsTotalChars)
            metricCard(value: "\(summary.currentStreak)\(strings.statsDaysUnit)", label: strings.statsStreak)
        }
    }

    private func metricCard(value: String, label: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(value)
                .font(.system(size: 20, weight: .semibold, design: .rounded))
                .foregroundStyle(theme.primaryText)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
            Text(label)
                .font(.caption)
                .foregroundStyle(theme.secondaryText)
                .lineLimit(1)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 12)
        .padding(.vertical, 12)
        .background(theme.secondaryBackground)
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private func trendCard(_ summary: UsageStatsSummary) -> some View {
        let series = selectedRange == 0 ? summary.daily7 : summary.daily30
        let maxCount = max(series.map(\.count).max() ?? 0, 1)

        return VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text(strings.statsTrend)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(theme.primaryText)
                Spacer()
                Picker("", selection: $selectedRange) {
                    Text(strings.statsRange7D).tag(0)
                    Text(strings.statsRange30D).tag(1)
                }
                .pickerStyle(.segmented)
                .frame(width: 140)
            }

            HStack(alignment: .bottom, spacing: selectedRange == 0 ? 8 : 3) {
                ForEach(series) { point in
                    let ratio = point.count > 0 ? CGFloat(point.count) / CGFloat(maxCount) : 0
                    let barHeight: CGFloat = point.count > 0 ? max(8, ratio * 88) : 3
                    RoundedRectangle(cornerRadius: 3, style: .continuous)
                        .fill(point.count > 0 ? theme.accent : theme.border)
                        .frame(maxWidth: .infinity)
                        .frame(height: barHeight)
                }
            }
            .frame(height: 92, alignment: .bottom)

            if let first = series.first, let last = series.last {
                HStack {
                    Text(shortDate(first.date))
                    Spacer()
                    Text(shortDate(last.date))
                }
                .font(.caption2.monospacedDigit())
                .foregroundStyle(theme.secondaryText)
            }
        }
        .padding(14)
        .background(theme.secondaryBackground)
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private func hourlyCard(_ summary: UsageStatsSummary) -> some View {
        let maxHour = max(summary.hourly.max() ?? 0, 1)

        return VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text(strings.statsActiveHours)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(theme.primaryText)
                Spacer()
                if let peak = summary.peakHour {
                    Text(strings.statsPeakHour(peak))
                        .font(.caption.monospacedDigit())
                        .foregroundStyle(theme.accent)
                }
            }

            HStack(alignment: .bottom, spacing: 2) {
                ForEach(0..<24, id: \.self) { hour in
                    let count = summary.hourly[hour]
                    let ratio = count > 0 ? CGFloat(count) / CGFloat(maxHour) : 0
                    let barHeight: CGFloat = count > 0 ? max(5, ratio * 48) : 2
                    let color: Color = count > 0
                        ? (hour == summary.peakHour ? theme.accent : theme.secondaryText.opacity(0.6))
                        : theme.border
                    RoundedRectangle(cornerRadius: 2, style: .continuous)
                        .fill(color)
                        .frame(maxWidth: .infinity)
                        .frame(height: barHeight)
                }
            }
            .frame(height: 52, alignment: .bottom)

            HStack {
                Text("00")
                Spacer()
                Text("06")
                Spacer()
                Text("12")
                Spacer()
                Text("18")
                Spacer()
                Text("23")
            }
            .font(.caption2.monospacedDigit())
            .foregroundStyle(theme.secondaryText)
        }
        .padding(14)
        .background(theme.secondaryBackground)
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private func hostsCard(_ summary: UsageStatsSummary) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(strings.statsDevices)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(theme.primaryText)

            if summary.hosts.isEmpty {
                Text(strings.statsEmpty)
                    .font(.caption)
                    .foregroundStyle(theme.secondaryText)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.vertical, 4)
            } else {
                let maxVal = max(summary.hosts.first?.count ?? 1, 1)
                ForEach(summary.hosts) { item in
                    let pct = summary.totalCount > 0 ? Int(Double(item.count) * 100.0 / Double(summary.totalCount)) : 0
                    VStack(alignment: .leading, spacing: 4) {
                        HStack {
                            Text(item.host)
                                .font(.subheadline)
                                .foregroundStyle(theme.primaryText)
                                .lineLimit(1)
                            Spacer()
                            Text("\(item.count) (\(pct)%)")
                                .font(.caption.monospacedDigit())
                                .foregroundStyle(theme.secondaryText)
                        }
                        GeometryReader { geo in
                            ZStack(alignment: .leading) {
                                Capsule().fill(theme.border)
                                Capsule()
                                    .fill(theme.accent)
                                    .frame(width: max(6, geo.size.width * CGFloat(item.count) / CGFloat(maxVal)))
                            }
                        }
                        .frame(height: 6)
                    }
                }
            }
        }
        .padding(14)
        .background(theme.secondaryBackground)
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private var resetButton: some View {
        Button {
            showResetConfirm = true
        } label: {
            Text(strings.statsResetButton)
                .font(.subheadline.weight(.medium))
                .foregroundStyle(theme.statusBarError)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 12)
                .background(theme.secondaryBackground)
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .overlay(
                    RoundedRectangle(cornerRadius: 12, style: .continuous)
                        .stroke(theme.border, lineWidth: 1)
                )
        }
        .buttonStyle(.plain)
    }

    private func shortDate(_ date: String) -> String {
        guard date.count >= 10 else { return date }
        let start = date.index(date.startIndex, offsetBy: 5)
        return String(date[start...])
    }

    private func formatCompact(_ n: Int) -> String {
        if n >= 1_000_000 { return String(format: "%.1fM", Double(n) / 1_000_000) }
        if n >= 10_000 { return String(format: "%.1fK", Double(n) / 1_000) }
        return "\(n)"
    }
}
