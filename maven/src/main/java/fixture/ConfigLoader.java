package fixture;

import java.io.InputStream;
import org.yaml.snakeyaml.Yaml;

/** Loads an {@link AppConfig} from YAML. */
public final class ConfigLoader {
    private ConfigLoader() {}

    public static AppConfig load(InputStream in) {
        Yaml yaml = new Yaml();
        return yaml.loadAs(in, AppConfig.class);
    }
}
