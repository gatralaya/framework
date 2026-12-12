import { getLang } from "../../index/view/i18n";

export function formatRelativeTime(value: string, now = Date.now()) {
  const differenceInSeconds = (new Date(value).getTime() - now) / 1000;
  const absoluteDifference = Math.abs(differenceInSeconds);
  const relativeTime = new Intl.RelativeTimeFormat(getLang(), {
    numeric: "auto",
  });

  if (absoluteDifference < 45) return relativeTime.format(0, "second");

  const units: {
    unit: Intl.RelativeTimeFormatUnit;
    seconds: number;
    threshold: number;
  }[] = [
    { unit: "minute", seconds: 60, threshold: 45 * 60 },
    { unit: "hour", seconds: 60 * 60, threshold: 22 * 60 * 60 },
    { unit: "day", seconds: 24 * 60 * 60, threshold: 26 * 24 * 60 * 60 },
    { unit: "month", seconds: 30 * 24 * 60 * 60, threshold: 320 * 24 * 60 * 60 },
    { unit: "year", seconds: 365 * 24 * 60 * 60, threshold: Infinity },
  ];
  const { unit, seconds } =
    units.find(({ threshold }) => absoluteDifference < threshold) ??
    units[units.length - 1]!;

  return relativeTime.format(
    Math.round(differenceInSeconds / seconds),
    unit,
  );
}
