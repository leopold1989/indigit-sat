// 一次性的 Orekit 地影时长基准。它不是 Go 默认路径，也不是插件宿主。
// 权威光照和能量账仍在 Go。这个程序只打印参考时长，不写回方案。
// 输出是 simulated，科学状态是 unverified。不是飞行预测，也不是 STK 或 GMAT 的替代。

import java.util.ArrayList;
import java.util.Locale;
import org.hipparchus.CalculusFieldElement;
import org.hipparchus.geometry.euclidean.threed.FieldVector3D;
import org.hipparchus.geometry.euclidean.threed.Vector3D;
import org.hipparchus.ode.events.Action;
import org.orekit.bodies.OneAxisEllipsoid;
import org.orekit.frames.Frame;
import org.orekit.frames.Transform;
import org.orekit.orbits.KeplerianOrbit;
import org.orekit.orbits.PositionAngleType;
import org.orekit.propagation.analytical.KeplerianPropagator;
import org.orekit.propagation.events.AbstractDetector;
import org.orekit.propagation.events.CylindricalShadowEclipseDetector;
import org.orekit.propagation.events.EclipseDetector;
import org.orekit.time.AbsoluteDate;
import org.orekit.time.FieldAbsoluteDate;
import org.orekit.utils.Constants;
import org.orekit.utils.ExtendedPositionProvider;
import org.orekit.utils.TimeStampedPVCoordinates;

public final class EclipseBench {
  static final double EARTH_RADIUS_M = 6378137.0;
  static final double MU = 3.986004418e14;
  static final double J2 = 0.00108263;
  static final double SUN_SYNC_PERIOD_S = 31556925.2;
  static final double SOLAR_DECLINATION_RAD = 0.0;

  public static void main(String[] args) {
    Locale.setDefault(Locale.US);
    Frame inertial = new Frame(Frame.getRoot(), Transform.IDENTITY, "bench-inertial", true);
    AbsoluteDate epoch = AbsoluteDate.ARBITRARY_EPOCH;
    double sunRadius = Constants.SUN_RADIUS;
    double au = Constants.IAU_2012_ASTRONOMICAL_UNIT;
    FixedSun sun = new FixedSun(au);
    OneAxisEllipsoid earth = new OneAxisEllipsoid(EARTH_RADIUS_M, 0.0, inertial);
    System.out.printf("sun_radius_m %.10e%n", sunRadius);
    System.out.printf("sun_distance_m %.10e%n", au);
    System.out.printf("earth_radius_m %.1f%n", EARTH_RADIUS_M);
    System.out.printf("earth_flattening 0%n");
    System.out.printf("mu %.15e%n", MU);
    System.out.printf("max_check_s %.1f%n", EclipseDetector.DEFAULT_MAX_CHECK);
    System.out.printf("threshold_s %.1e%n", EclipseDetector.DEFAULT_THRESHOLD);
    runCase("scheme-a", 500000.0, 6.0, inertial, epoch, sun, sunRadius, earth);
    runCase("scheme-b", 600000.0, 10.5, inertial, epoch, sun, sunRadius, earth);
  }

  static void runCase(String id, double altitude, double ltan, Frame frame, AbsoluteDate epoch,
                      FixedSun sun, double sunRadius, OneAxisEllipsoid earth) {
    double a = EARTH_RADIUS_M + altitude;
    double n = Math.sqrt(MU / (a * a * a));
    double cosi = sunSyncCosine(EARTH_RADIUS_M, a, n, J2, SUN_SYNC_PERIOD_S);
    double inc = Math.acos(cosi);
    double raan = (ltan - 12.0) * Math.PI / 12.0;
    double sinBeta = Math.cos(SOLAR_DECLINATION_RAD) * Math.sin(inc) * Math.sin(raan)
        + Math.sin(SOLAR_DECLINATION_RAD) * Math.cos(inc);
    double beta = Math.asin(sinBeta);
    double period = 2.0 * Math.PI / n;
    KeplerianOrbit orbit = new KeplerianOrbit(
        a, 0.0, inc, 0.0, raan, 0.0, PositionAngleType.TRUE, frame, epoch, MU);
    Run conical = duration(orbit, new EclipseDetector(sun, sunRadius, earth).withUmbra().withMargin(0.0), epoch, period);
    Run cylindrical = duration(orbit, new CylindricalShadowEclipseDetector(
        sun, EARTH_RADIUS_M, (state, detector, increasing) -> Action.CONTINUE), epoch, period);
    System.out.printf("case %s%n", id);
    System.out.printf("  altitude_m %.6f%n", altitude);
    System.out.printf("  ltan_h %.6f%n", ltan);
    System.out.printf("  inclination_rad %.12f%n", inc);
    System.out.printf("  raan_rad %.12f%n", raan);
    System.out.printf("  beta_rad %.12f%n", beta);
    System.out.printf("  period_s %.12f%n", period);
    System.out.printf("  conical_umbra_s %.12f events %d g0 %.6e%n", conical.seconds, conical.events, conical.g0);
    System.out.printf("  cylindrical_detector_s %.12f events %d g0 %.6e%n", cylindrical.seconds, cylindrical.events, cylindrical.g0);
  }

  static <T extends AbstractDetector<T>> Run duration(KeplerianOrbit orbit, T detector, AbsoluteDate t0, double period) {
    ArrayList<Ev> events = new ArrayList<>();
    T watched = detector.withHandler((state, d, increasing) -> {
      events.add(new Ev(state.getDate().durationFrom(t0), increasing));
      return Action.CONTINUE;
    });
    KeplerianPropagator propagator = new KeplerianPropagator(orbit);
    double g0 = watched.g(propagator.getInitialState());
    propagator.addEventDetector(watched);
    propagator.propagate(t0.shiftedBy(period));
    events.sort((left, right) -> Double.compare(left.t, right.t));
    boolean inside = g0 < 0.0;
    double cursor = 0.0;
    double total = 0.0;
    for (Ev event : events) {
      if (event.t < -1e-9 || event.t > period + 1e-9) {
        throw new IllegalStateException("event outside one period: " + event.t);
      }
      if (inside) {
        total += event.t - cursor;
      }
      inside = !event.increasing;
      cursor = event.t;
    }
    if (inside) {
      total += period - cursor;
    }
    if (total < 0.0 || total > period + 1e-6) {
      throw new IllegalStateException("duration out of range: " + total);
    }
    return new Run(total, events.size(), g0);
  }

  static double sunSyncCosine(double radius, double a, double meanMotion, double j2, double sunSyncPeriod) {
    double omega = 2.0 * Math.PI / sunSyncPeriod;
    double scale = meanMotion * j2 * (radius / a) * (radius / a);
    return -(2.0 / 3.0) * omega / scale;
  }

  static final class Run {
    final double seconds;
    final int events;
    final double g0;
    Run(double seconds, int events, double g0) {
      this.seconds = seconds;
      this.events = events;
      this.g0 = g0;
    }
  }

  static final class Ev {
    final double t;
    final boolean increasing;
    Ev(double t, boolean increasing) {
      this.t = t;
      this.increasing = increasing;
    }
  }

  static final class FixedSun implements ExtendedPositionProvider {
    final double distance;
    FixedSun(double distance) { this.distance = distance; }
    @Override public TimeStampedPVCoordinates getPVCoordinates(AbsoluteDate date, Frame frame) {
      return new TimeStampedPVCoordinates(date, new Vector3D(distance, 0.0, 0.0), Vector3D.ZERO);
    }
    @Override public Vector3D getPosition(AbsoluteDate date, Frame frame) {
      return new Vector3D(distance, 0.0, 0.0);
    }
    @Override public <T extends CalculusFieldElement<T>> FieldVector3D<T> getPosition(FieldAbsoluteDate<T> date, Frame frame) {
      T zero = date.getField().getZero();
      return new FieldVector3D<>(zero.add(distance), zero, zero);
    }
  }
}
